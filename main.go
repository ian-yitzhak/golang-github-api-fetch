package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type GitHubUser struct {
	Login       string `json:"login"`
	Name        string `json:"name"`
	Company     string `json:"company"`
	Blog        string `json:"blog"`
	Location    string `json:"location"`
	PublicRepos int    `json:"public_repos"`
	Followers   int    `json:"followers"`
	Following   int    `json:"following"`
	HTMLURL     string `json:"html_url"`
}

func main() {
	// Example username replace with your username
	username := "ian-yitzhak"

	// GitHub API endpoint
	url := fmt.Sprintf("https://api.github.com/users/%s", username)

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching data:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	var user GitHubUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		fmt.Println("Error decoding JSON:", err)
		os.Exit(1)
	}

	// Print user info
	fmt.Println("===== GitHub User Info =====")
	fmt.Printf("Username: %s\n", user.Login)
	fmt.Printf("Name: %s\n", user.Name)
	fmt.Printf("Company: %s\n", user.Company)
	fmt.Printf("Blog: %s\n", user.Blog)
	fmt.Printf("Location: %s\n", user.Location)
	fmt.Printf("Public Repos: %d\n", user.PublicRepos)
	fmt.Printf("Followers: %d\n", user.Followers)
	fmt.Printf("Following: %d\n", user.Following)
	fmt.Printf("Profile: %s\n", user.HTMLURL)
}
