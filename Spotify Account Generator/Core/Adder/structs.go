package add

import (
	tls_client "github.com/bogdanfinn/tls-client"
)

type Config struct {
	License        string `json:"license"`
	Threads        int    `json:"threads"`
	Proxyless      bool   `json:"proxyless"`
	APIKey         string `json:"apiKey"`
	Fingerprinting struct {
		UserAgent     string `json:"userAgent"`
		ChromeVersion string `json:"chromeVersion"`
		ClientTimeout int    `json:"clientTimeout"`
	} `json:"fingerprinting"`
}

type Instance struct {
	Client                    tls_client.HttpClient
	OS                        string
	SechChUa                  string
	UserAgent                 string
	Csrf                      string
	FlowId                    string
	Email, Password, Username string
	Birthdate, Gender         string
	Address                   string
	SessionToken              string
	InviteToken               string
	PlaceId                   string
}

type RegisterPayload struct {
	AccountDetails struct {
		Birthdate    string `json:"birthdate"`
		ConsentFlags struct {
			EulaAgreed      bool `json:"eula_agreed"`
			SendEmail       bool `json:"send_email"`
			ThirdPartyEmail bool `json:"third_party_email"`
		} `json:"consent_flags"`
		DisplayName                string `json:"display_name"`
		EmailAndPasswordIdentifier struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		} `json:"email_and_password_identifier"`
		Gender int `json:"gender"`
	} `json:"account_details"`
	CallbackURI string `json:"callback_uri"`
	ClientInfo  struct {
		APIKey         string `json:"api_key"`
		AppVersion     string `json:"app_version"`
		Capabilities   []int  `json:"capabilities"`
		InstallationID string `json:"installation_id"`
		Platform       string `json:"platform"`
	} `json:"client_info"`
	Tracking struct {
		CreationFlow  string `json:"creation_flow"`
		CreationPoint string `json:"creation_point"`
		Referrer      string `json:"referrer"`
	} `json:"tracking"`
	RecaptchaToken string `json:"recaptcha_token"`
	SubmissionID   string `json:"submission_id"`
}
