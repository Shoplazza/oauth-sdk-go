package main

import (
	"time"

	co "github.com/Shoplazza/oauth-sdk-go"
	"github.com/Shoplazza/oauth-sdk-go/shoplazza"
	"github.com/gin-gonic/gin"
)

type Token struct {
	Id          int       `json:"id"`
	AccessToken string    `json:"access_token"`
	Shop        string    `json:"shop"`
	StoreId     string    `json:"store_id"`
	ExpiredAt   time.Time `json:"expired_at"`
}

func main() {
	oauth := &co.Config{
		ClientID:     "YOUR_CLIENT_ID",     // your app client id
		ClientSecret: "YOUR_CLIENT_SECRET", // your app client secret
		Endpoint:     shoplazza.Endpoint,
		RedirectURI:  "https://your-app.example.com/oauth_sdk/redirect_uri", // your app redirect uri, you need to replace the your-app.example.com with your service domain
		Scopes:       []string{"read_shop", "write_shop"},                   // []string{"scope1", "scope2"}
	}

	oauthMid := co.NewGinMiddleware(oauth)
	// app uri endpoint
	// if your redirect uri is 'https://your-app.example.com/oauth_sdk/app_uri', the app uri endpoint will be /oauth_sdk/app_uri
	oauthMid.SetRequestPath("/oauth_sdk/app_uri")
	// redirect uri endpoint
	// if your redirect uri is 'https://your-app.example.com/oauth_sdk/redirect_uri', the redirect uri endpoint will be /oauth_sdk/redirect_uri
	oauthMid.SetCallbackPath("/oauth_sdk/redirect_uri")
	oauthMid.IgnoreState()

	r := gin.New()
	r.Use(oauthMid.Handler())

	r.GET("/oauth_sdk/redirect_uri", func(c *gin.Context) {
		t, _ := c.Get("oauth2.token")
		token := t.(*co.Token)
		c.JSON(200, token)
	})

	r.Run(":8080") // :your app server port
}
