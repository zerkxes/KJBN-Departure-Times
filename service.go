package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"kjbndeparturetimes/models"
	"net/http"
	"net/url"
	"sort"
	"time"
)

func FindNearbyStops(
	ctx context.Context,
	lat, lon float64,
	radiusMeters int,
	apiKey string,
) ([]models.StopPoint, error) {
	endpoint := fmt.Sprintf(
		"%s/StopPoint/?lat=%f&lon=%f&stopTypes=NaptanPublicBusCoachTram,NaptanMetroStation,NaptanRailStation&radius=%d&returnLines=true",
		tflBaseURL,
		lat,
		lon,
		radiusMeters,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create nearby stops request: %w", err)
	}

	setTfLHeaders(req)

	if apiKey != "" {
		q := req.URL.Query()
		q.Add("app_key", apiKey)
		req.URL.RawQuery = q.Encode()
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch nearby stops: %w", err)
	}

	defer resp.Body.Close()

	body, err := responseBody(resp)
	if err != nil {
		return nil, fmt.Errorf("read nearby stops response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"tfl api error: status code %d, body: %s",
			resp.StatusCode,
			string(body),
		)
	}

	var result models.StopPointResponse

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode nearby stops response: %w", err)
	}

	sort.Slice(result.StopPoints, func(i, j int) bool {
		return result.StopPoints[i].Distance < result.StopPoints[j].Distance
	})

	return result.StopPoints, nil
}

func GetArrivals(
	ctx context.Context,
	stopID string,
	apiKey string,
) ([]models.Prediction, error) {
	endpoint := fmt.Sprintf(
		"%s/StopPoint/%s/Arrivals",
		tflBaseURL,
		url.PathEscape(stopID),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create arrivals request: %w", err)
	}

	setTfLHeaders(req)

	if apiKey != "" {
		q := req.URL.Query()
		q.Add("app_key", apiKey)
		req.URL.RawQuery = q.Encode()
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch arrivals for stop %s: %w", stopID, err)
	}

	defer resp.Body.Close()

	body, err := responseBody(resp)
	if err != nil {
		return nil, fmt.Errorf("read arrivals response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"tfl api error for stop %s: status code %d, body: %s",
			stopID,
			resp.StatusCode,
			string(body),
		)
	}

	var predictions []models.Prediction

	if err := json.Unmarshal(body, &predictions); err != nil {
		return nil, fmt.Errorf("decode arrivals response: %w", err)
	}

	sort.Slice(predictions, func(i, j int) bool {
		return predictions[i].TimeToStation < predictions[j].TimeToStation
	})

	return predictions, nil
}

func setTfLHeaders(req *http.Request) {
	req.Header.Set(
		"User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) "+
			"AppleWebKit/537.36 (KHTML, like Gecko) "+
			"Chrome/120.0.0.0 Safari/537.36",
	)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip")
}

func responseBody(resp *http.Response) ([]byte, error) {
	var reader io.Reader = resp.Body

	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("create gzip reader: %w", err)
		}

		defer gzipReader.Close()
		reader = gzipReader
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}

	return body, nil
}
