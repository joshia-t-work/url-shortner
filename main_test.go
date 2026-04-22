package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
	"url-shortener/database"
	"url-shortener/messaging"
)

type TestContext struct {
	token string
	code  string
}

func test() {
	context := &TestContext{}
	clearDatabase()
	simulateCreateUser()
	simulateLogin(context)
	simulateCreateShortURL(context)
	simulateRedirect(context.code)
}

func clearDatabase() {
	TEST_USERNAME := "testuser292381"

	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("Could not connect to DB:", err)
	}
	defer db.Close()

	conn, ch, err := messaging.InitRabbitMQ()
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	defer ch.Close()

	// force remove from database if user exists
	db.Exec("DELETE FROM users WHERE username = ?", TEST_USERNAME)
	delay()
}

func simulateCreateUser() {
	TEST_USERNAME := "testuser292381"

	// post to /register with TEST_USERNAME and some password
	// check database for user
	postBody := fmt.Sprintf(`{"username": "%s", "password": "testpassword"}`, TEST_USERNAME)
	resp, err := http.Post("http://localhost:8080/register", "application/json", bytes.NewBuffer([]byte(postBody)))
	if err != nil {
		log.Fatal("Failed to create user:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("Failed to create user, status code:", resp.StatusCode)
	}
	delay()
}

func simulateLogin(context *TestContext) {
	TEST_USERNAME := "testuser292381"
	// post to /login with TEST_USERNAME and some password
	postBody := fmt.Sprintf(`{"username": "%s", "password": "testpassword"}`, TEST_USERNAME)
	resp, err := http.Post("http://localhost:8080/login", "application/json", bytes.NewBuffer([]byte(postBody)))
	if err != nil {
		log.Fatal("Failed to login:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("Failed to login, status code:", resp.StatusCode)
	}
	delay()

	// read token from response body and save to context
	var loginResponse struct {
		Token string `json:"token"`
	}
	err = json.NewDecoder(resp.Body).Decode(&loginResponse)
	if err != nil {
		log.Fatal("Failed to decode login response:", err)
	}
	context.token = loginResponse.Token
}

func simulateRemoval(context *TestContext) {
	// post to /remove with some code and context token
	postBody := fmt.Sprintf(`{"code": "abc123", "token": "%s"}`, context.token)
	req, err := http.NewRequest("POST", "http://localhost:8080/remove", bytes.NewBuffer([]byte(postBody)))
	if err != nil {
		log.Fatal("Failed to create removal request:", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("Failed to remove URL:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("Failed to remove URL, status code:", resp.StatusCode)
	}
}

func simulateCreateShortURL(context *TestContext) {
	// post to /shorten with some URL and context token
	postBody := fmt.Sprintf(`{"url": "http://example.com", "token": "%s"}`, context.token)
	req, err := http.NewRequest("POST", "http://localhost:8080/shorten", bytes.NewBuffer([]byte(postBody)))
	if err != nil {
		log.Fatal("Failed to create shorten request:", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal("Failed to create short URL:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatal("Failed to create short URL, status code:", resp.StatusCode)
	}

	// read short code from response body
	var shortenResponse struct {
		ShortCode string `json:"short_code"`
	}
	err = json.NewDecoder(resp.Body).Decode(&shortenResponse)
	if err != nil {
		log.Fatal("Failed to decode shorten response:", err)
	}

	// return short code
	fmt.Println("Short code created:", shortenResponse.ShortCode)
	context.code = shortenResponse.ShortCode
}

func simulateRedirect(shortCode string) {
	// get to /:code with the short code
	resp, err := http.Get("http://localhost:8080/" + shortCode)
	if err != nil {
		log.Fatal("Failed to redirect:", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 301 {
		log.Fatal("Failed to redirect, status code:", resp.StatusCode)
	}

	// should be redirected to original URL
	redirectURL := resp.Header.Get("Location")
	fmt.Println("Redirected to:", redirectURL)
}

func delay() {
	time.Sleep(1 * time.Second)
}
