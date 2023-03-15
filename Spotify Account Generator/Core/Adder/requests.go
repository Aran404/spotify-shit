package add

import (
	"encoding/json"
	"errors"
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

	in.AddHeaders(common, headers, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (in *Instance) CreateSession() error {
	resp, err := in.Request("GET", "https://accounts.spotify.com/en/login?continue=https%3A%2F%2Faccounts.spotify.com%2Fen%2Fstatus", nil, map[string]string{}, true)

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

	return nil
}

func (in *Instance) Login(token string) error {
	resp, err := in.Request("POST", "https://accounts.spotify.com/login/password", strings.NewReader("username="+in.Email+"&password="+in.Password+"&remember=true&recaptchaToken="+token+"&continue=https%3A%2F%2Faccounts.spotify.com%2Fen%2Fstatus&flowId="+in.FlowId), map[string]string{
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

	var response map[string]interface{}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}

	if response["result"] == "ok" {
		return nil
	}

	switch response["error"].(string) {
	case "errorInvalidCredentials":
		return InvalidCredentialsError
	case "errorUnknown":
		return UnknownError
	default:
		return errors.New(response["error"].(string))
	}
}

func (in *Instance) GetUserInfo() (map[string]map[string]interface{}, error) {
	resp, err := in.Request("GET", "https://www.spotify.com/api/account-settings/v1/profile", nil, map[string]string{
		"content-type": "application/json",
		"host":         "www.spotify.com",
		"referer":      "https://www.spotify.com/ca-en/account/overview/",
	}, true)

	if err != nil {
		return map[string]map[string]interface{}{}, err
	}

	var response map[string]map[string]interface{}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return map[string]map[string]interface{}{}, err
	}

	return response, nil
}

func (in *Instance) ChangeUserRegion() error {
	resp, err := in.Request("PUT", "https://www.spotify.com/api/account-settings/v1/profile", strings.NewReader(`{"profile":{"email":"`+in.Email+`","gender":"`+in.Gender+`","birthdate":"`+in.Birthdate+`","country":"TR"}}`), map[string]string{
		"host":         "www.spotify.com",
		"referer":      "https://www.spotify.com/ca-en/account/overview/",
		"x-csrf-token": in.Csrf,
	}, true)

	if err != nil {
		return err
	}

	var response map[string]interface{}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("%v Status Code: %v. Response: %v", "Could not change users region.", resp.StatusCode, response["error"])
	}

	return nil
}

func (in *Instance) GetAddressId() error {
	resp, err := in.Request("POST", "https://www.spotify.com/api/family/v1/family/address/autocomplete/", strings.NewReader(`{"address":"`+in.Address+`","country":"TR","sessionToken":"`+in.SessionToken+`"}`), map[string]string{
		"content-type": "application/json",
		"host":         "www.spotify.com",
		"referer":      "https://www.spotify.com/tr-en/family/join/address/" + in.InviteToken + "/",
	}, true)

	if err != nil {
		return err
	}

	var response map[string][]map[string]interface{}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}

	fmt.Println(response)

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("%v Status Code: %v", "Could not get PlaceId.", resp.StatusCode)
	}

	for _, v := range response["addresses"] {
		if v["address"].(string) == in.Address {
			in.PlaceId = v["placeId"].(string)
		}
	}

	return nil
}

func (in *Instance) VerifyAddress() error {
	resp, err := in.Request("POST", "https://www.spotify.com/api/family/v1/family/address/verify/", strings.NewReader(`{"address":"`+in.Address+`","placeId":"`+in.PlaceId+`","isMaster":false}`), map[string]string{
		"content-type": "application/json",
		"host":         "www.spotify.com",
		"referer":      "https://www.spotify.com/tr-en/family/join/address/" + in.InviteToken + "/",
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

	if !Ok(resp.StatusCode) {
		// return fmt.Errorf("%v Status Code: %v. Response: %v", "Could not verify address.", resp.StatusCode, response["error"])
	}

	return nil
}

func (in *Instance) SubmitFamilyCaptcha(token string) error {
	resp, err := in.Request("POST", "https://www.spotify.com/api/family/v1/family/recaptcha/assess/", strings.NewReader(`{"responseToken":"`+token+`"}`), map[string]string{
		"content-type": "application/json",
		"host":         "www.spotify.com",
		"referer":      "https://www.spotify.com/tr-en/family/join/address/" + in.InviteToken + "/",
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

	if !Ok(resp.StatusCode) {
		// return fmt.Errorf("%v Status Code: %v. Response: %v", "Could not verify address.", resp.StatusCode, response["error"])
	}

	return nil
}

func (in *Instance) AddUserToPlan() error {
	fmt.Println(`{"address":"` + in.Address + `","placeId":"` + in.PlaceId + `","inviteToken":"` + in.InviteToken + `"}`)
	resp, err := in.Request("POST", "https://www.spotify.com/api/family/v1/family/member/", strings.NewReader(`{"address":"`+in.Address+`","placeId":"`+in.PlaceId+`","inviteToken":"`+in.InviteToken+`"}`), map[string]string{
		"content-type": "application/json",
		"host":         "www.spotify.com",
		"referer":      "https://www.spotify.com/tr-en/family/join/address/" + in.InviteToken + "/",
		"x-csrf-token": in.Csrf,
		"cookie":       "_gali=confirm-address-dialog",
	}, true)

	if err != nil {
		return err
	}

	fmt.Println(resp.StatusCode)
	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	fmt.Println(string(bodyText))

	// var response map[string]interface{}

	// if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
	// 	return err
	// }

	// if !Ok(resp.StatusCode) {
	// 	return fmt.Errorf("%v Status Code: %v. Response: %v", "Could not add user to plan.", resp.StatusCode, response["error"])
	// }

	return nil
}

// func (in *Instance )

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
