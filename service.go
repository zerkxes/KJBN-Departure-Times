package main

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"kjbndeparturetimes/models"
	"net/http"
	"net/url"
	"sort"
	"time"
)

func FindNearbyStops(lat, lon float64, radiusMeters int, apiKey string) ([]models.StopPoint, error) {
	//GET https://api.tfl.gov.uk/StopPoint/?lat=51.51485442705709&lon=-0.12838714276461574&stopTypes=NaptanPublicBusCoachTram,NaptanMetroStation,NaptanRailStation&radius=400 HTTP/1.1
	endpoint := fmt.Sprintf("%s/StopPoint/?lat=%f&lon=%f&stopTypes=NaptanPublicBusCoachTram,NaptanMetroStation,NaptanRailStation&radius=%d&returnLines=true",
		tflBaseURL, lat, lon, radiusMeters)

	req, err := http.NewRequest("GET", endpoint, nil)

	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")

	if apiKey != "" {
		q := req.URL.Query()
		q.Add("app_key", apiKey)
		req.URL.RawQuery = q.Encode()
	}

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// if resp.StatusCode != http.StatusOK {
	// 	return nil, fmt.Errorf("tfl api error: status code %d", resp.StatusCode)
	// }

	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzipReader.Close()
		resp.Body = gzipReader
	}

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("tfl api error: status code %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var result models.StopPointResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	sort.Slice(result.StopPoints, func(i, j int) bool {
		return result.StopPoints[i].Distance < result.StopPoints[j].Distance
	})

	return result.StopPoints, nil
}

func GetArrivals(stopID string, apiKey string) ([]models.Prediction, error) {
	//GET https://api.tfl.gov.uk/StopPoint/940GZZLUASL/Arrivals HTTP/1.1
	endpoint := fmt.Sprintf("%s/StopPoint/%s/Arrivals", tflBaseURL, url.PathEscape(stopID))

	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Connection", "keep-alive")

	if apiKey != "" {
		q := req.URL.Query()
		q.Add("app_key", apiKey)
		req.URL.RawQuery = q.Encode()
	}

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzipReader.Close()
		resp.Body = gzipReader
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tfl api error: status code %d", resp.StatusCode)
	}
	// if resp.StatusCode != http.StatusOK {
	// 	bodyBytes, _ := io.ReadAll(resp.Body)
	// 	return nil, fmt.Errorf("tfl api error: status code %d, body: %s", resp.StatusCode, string(bodyBytes))
	// }

	var predictions []models.Prediction
	if err := json.NewDecoder(resp.Body).Decode(&predictions); err != nil {
		return nil, err
	}

	sort.Slice(predictions, func(i, j int) bool {
		return predictions[i].TimeToStation < predictions[j].TimeToStation
	})

	return predictions, nil
}
