package e2e

import "testing"

// TestSmokeFlow проверяет минимальный рабочий сценарий через API Gateway
func TestSmokeFlow(t *testing.T) {
	client := SetupTest(t)

	user := client.CreateTestUser(t)
	defer client.CleanupTestUser(t, user)

	AssertNotEmpty(t, user.AccessToken, "registration access token")
	AssertNotEmpty(t, user.UserID, "user_id")

	loginData := map[string]interface{}{
		"username": user.Username,
		"password": user.Password,
	}

	resp, err := client.DoRequest("POST", client.config.APIGatewayURL+"/api/v1/auth/login", loginData, nil)
	if err != nil {
		t.Fatalf("Failed to login: %v", err)
	}

	var loginResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}

	if err := client.ParseResponse(resp, &loginResp); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}

	AssertNotEmpty(t, loginResp.AccessToken, "login access token")
	client.SetToken(loginResp.AccessToken)

	resp, err = client.DoRequest("GET", client.config.APIGatewayURL+"/api/v1/users/profile", nil, nil)
	if err != nil {
		t.Fatalf("Failed to get profile: %v", err)
	}

	var profileResp struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}

	if err := client.ParseWrappedResponse(resp, &profileResp); err != nil {
		t.Fatalf("Failed to parse profile response: %v", err)
	}

	AssertEqual(t, user.Email, profileResp.Email, "email")

	resp, err = client.DoRequest("GET", client.config.APIGatewayURL+"/api/v1/content/movies/search?q=smoke", nil, nil)
	if err != nil {
		t.Fatalf("Failed to search movies: %v", err)
	}
	AssertStatusCode(t, resp, 200)

	resp, err = client.DoRequest("GET", client.config.APIGatewayURL+"/api/v1/analytics/realtime", nil, nil)
	if err != nil {
		t.Fatalf("Failed to get realtime analytics: %v", err)
	}
	AssertStatusCode(t, resp, 200)

	if loginResp.RefreshToken != "" {
		refreshData := map[string]interface{}{
			"refresh_token": loginResp.RefreshToken,
		}

		resp, err = client.DoRequest("POST", client.config.APIGatewayURL+"/api/v1/auth/refresh", refreshData, nil)
		if err != nil {
			t.Fatalf("Failed to refresh token: %v", err)
		}

		var refreshResp struct {
			AccessToken string `json:"access_token"`
		}

		if err := client.ParseResponse(resp, &refreshResp); err != nil {
			t.Fatalf("Failed to parse refresh response: %v", err)
		}

		AssertNotEmpty(t, refreshResp.AccessToken, "refreshed access token")
		client.SetToken(refreshResp.AccessToken)
	}

	resp, err = client.DoRequest("POST", client.config.APIGatewayURL+"/api/v1/auth/logout", map[string]interface{}{
		"token": client.token,
	}, nil)
	if err != nil {
		t.Fatalf("Failed to logout: %v", err)
	}
	AssertStatusCode(t, resp, 200)
}
