package joiner

import (
	"fmt"
	"io"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) Request(method, url string, body io.Reader, headers map[string]string, common bool) (*http.Response, error) {
	req, err := http.NewRequest(method, url, body)

	if err != nil {
		return nil, err
	}

	fmt.Println(req)

	in.AddHeaders(common, headers, req)

	fmt.Println(req.Header)
	resp, err := in.Client.Do(req)

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (in *Instance) CreateSession() error {
	resp, err := in.Request("GET", "https://accounts.spotify.com/en/login", nil, map[string]string{}, true)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("Request returned a non 200 status code, Status Code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	for _, cookie := range resp.Cookies() {
		if cookie.Name == "sp_sso_csrf_token" {
			in.Csrf = cookie.Value
		}
	}
	in.FlowId = strings.Split(strings.Split(string(bodyText), `"flowId":"`)[1], `"`)[0]
	fmt.Println(resp.Cookies())
	fmt.Println(in.Csrf)

	return nil
}

func (in *Instance) Login(token string) error {
	fmt.Println("username=psnnico26%40gmail.com&password=Julia9800&remember=true&recaptchaToken=" + token + "&flowId=" + in.FlowId + "")
	resp, err := in.Request("POST", "https://accounts.spotify.com/login/password", strings.NewReader("username=psnnico26%40gmail.com&password=Julia9800&remember=true&recaptchaToken="+token+"&flowId="+in.FlowId+""), map[string]string{
		"host":         "accounts.spotify.com",
		"content-type": "application/x-www-form-urlencoded",
		"origin":       "https://accounts.spotify.com",
		"referer":      "https://accounts.spotify.com/en/login",
		"x-csrf-token": in.Csrf,
		"accept":       "application/json",
	}, true)

	if err != nil {
		return err
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	fmt.Println(string(bodyText))

	return nil
}

// func (in *Instance) Register(CaptchaToken string) error {
// 	Payload := RegisterPayload{
// 		AccountDetails: struct {
// 			Birthdate    string "json:\"birthdate\""
// 			ConsentFlags struct {
// 				EulaAgreed      bool "json:\"eula_agreed\""
// 				SendEmail       bool "json:\"send_email\""
// 				ThirdPartyEmail bool "json:\"third_party_email\""
// 			} "json:\"consent_flags\""
// 			DisplayName                string "json:\"display_name\""
// 			EmailAndPasswordIdentifier struct {
// 				Email    string "json:\"email\""
// 				Password string "json:\"password\""
// 			} "json:\"email_and_password_identifier\""
// 			Gender int "json:\"gender\""
// 		}{
// 			Birthdate: in.RandomDob(),
// 			ConsentFlags: struct {
// 				EulaAgreed      bool "json:\"eula_agreed\""
// 				SendEmail       bool "json:\"send_email\""
// 				ThirdPartyEmail bool "json:\"third_party_email\""
// 			}{
// 				EulaAgreed:      true,
// 				SendEmail:       true,
// 				ThirdPartyEmail: false,
// 			},
// 			DisplayName: in.Username,
// 			EmailAndPasswordIdentifier: struct {
// 				Email    string "json:\"email\""
// 				Password string "json:\"password\""
// 			}{
// 				Email:    in.Email,
// 				Password: in.Password,
// 			},
// 			Gender: 1,
// 		},
// 		CallbackURI: "https://www.spotify.com/signup/challenge?locale=ca-en",
// 		ClientInfo: struct {
// 			APIKey         string "json:\"api_key\""
// 			AppVersion     string "json:\"app_version\""
// 			Capabilities   []int  "json:\"capabilities\""
// 			InstallationID string "json:\"installation_id\""
// 			Platform       string "json:\"platform\""
// 		}{
// 			APIKey:         in.AppKey,
// 			AppVersion:     "v2",
// 			Capabilities:   []int{1},
// 			InstallationID: in.Spt,
// 			Platform:       "www",
// 		},
// 		Tracking: struct {
// 			CreationFlow  string "json:\"creation_flow\""
// 			CreationPoint string "json:\"creation_point\""
// 			Referrer      string "json:\"referrer\""
// 		}{
// 			CreationFlow:  "",
// 			CreationPoint: "spotify.com",
// 			Referrer:      "",
// 		},
// 		RecaptchaToken: CaptchaToken,
// 		SubmissionID:   in.SubmissionId,
// 	}

// 	Encoded, err := json.Marshal(&Payload)

// 	if err != nil {
// 		return err
// 	}

// 	resp, err := in.Request("POST", "https://spclient.wg.spotify.com/signup/public/v2/account/create", bytes.NewBuffer(Encoded), map[string]string{
// 		"content-type": "application/json",
// 		"origin":       "https://www.spotify.com",
// 		"referer":      "https://www.spotify.com/",
// 	}, true)

// 	defer resp.Body.Close()
// 	bodyText, err := io.ReadAll(resp.Body)

// 	if err != nil {
// 		return err
// 	}

// 	fmt.Println(string(bodyText))

// 	return nil
// }
