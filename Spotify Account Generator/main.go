package main

import (
	adder "SpotifyAdder/Core/Adder"
	client "SpotifyAdder/Core/Client"
	utils "SpotifyAdder/Core/Utils"
	"strings"

	capsolver "github.com/capsolver/capsolver-go"
	"github.com/google/uuid"
)

func main() {
	var (
		OS       string
		SechChUa string
	)
	_, details, tlsClient, err := client.NewTlsClient("BwDb63pG8-cc-tr-sid-99427963:7br85GkUF@gw.proxy.rainproxy.io:5959", true, 60)

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	userAgent := details["UserAgent"].(string)

	if strings.Contains(userAgent, "Chrome/") {
		SechChUa = strings.Split(strings.Split(userAgent, "Chrome/")[1], ".")[0]
	}

	if client.NotBlacklistedOS(userAgent) {
		if strings.Contains(userAgent, "Macintosh") {
			OS = "macOS"
		} else if strings.Contains(userAgent, "Windows") {
			OS = "Windows"
		}
	}

	in := adder.Instance{
		UserAgent:    userAgent,
		SechChUa:     SechChUa,
		OS:           OS,
		Client:       tlsClient,
		Email:        "Dno2fed@gmail.com",
		Password:     "JahSki5$",
		SessionToken: uuid.NewString(),
		Address:      "Emek, Namık Kemal Cd. No:54, 34785 Sancaktepe/İstanbul, Türkiye",
		InviteToken:  "7Z1cacZX3ZZ41y9",
	}

	var Status bool = false

	for i := 0; i < 5; i++ {
		err = in.CreateSession()

		if err != nil {
			utils.LogError("%v", err)
			return
		}

		capSolver := capsolver.CapSolver{ApiKey: "CAI-A1AE6066CD4B7A119D885C05F7227B05"}

		s, err := capSolver.Solve(
			map[string]any{
				"type":          "ReCaptchaV3EnterpriseTask",
				"websiteURL":    "https://accounts.spotify.com/en/login",
				"websiteKey":    "6LfCVLAUAAAAALFwwRnnCJ12DalriUGbj8FW_J39",
				"pageAction":    "accounts/login",
				"minScore":      0.9,
				"userAgent":     in.UserAgent,
				"proxyType":     "https",
				"proxyAddress":  "gw.proxy.rainproxy.io",
				"proxyPort":     5959,
				"proxyLogin":    "BwDb63pG8-cc-tr-sid-99427963",
				"proxyPassword": "7br85GkUF",
			})

		if err != nil {
			utils.LogError("%v", err)
			continue
		}

		err = in.Login(s.Solution.GRecaptchaResponse)

		if err != nil {
			utils.LogError("%v", err)

			if err == adder.UnknownError {
				continue
			} else if err == adder.RateLimited {
				// Do something
			}

		} else {
			Status = true
			break
		}
	}

	if Status {
		utils.LogInfo("%v", "Successfully Logged In")
	} else {
		// Do something
	}

	info, err := in.GetUserInfo()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	in.Birthdate = info["profile"]["birthdate"].(string)
	in.Gender = info["profile"]["gender"].(string)

	if info["profile"]["country"].(string) != "TR" {
		if !utils.CheckTurkeyCountry(info["options"]["available_countries"].([]interface{})) {
			utils.LogError("Proxy is not located in turkey >> %v", "CHANGE LATER")
			return
		}

		err = in.ChangeUserRegion()

		if err != nil {
			utils.LogError("%v", err)
			return
		}
	}

	err = in.GetAddressId()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	err = in.VerifyAddress()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	capSolver := capsolver.CapSolver{ApiKey: "CAI-A1AE6066CD4B7A119D885C05F7227B05"}

	s, err := capSolver.Solve(
		map[string]any{
			"type":          "ReCaptchaV3EnterpriseTask",
			"websiteURL":    "https://accounts.spotify.com/en/login",
			"websiteKey":    "6LfCVLAUAAAAALFwwRnnCJ12DalriUGbj8FW_J39",
			"pageAction":    "family/join_save_address",
			"minScore":      0.9,
			"userAgent":     in.UserAgent,
			"proxyType":     "https",
			"proxyAddress":  "gw.proxy.rainproxy.io",
			"proxyPort":     5959,
			"proxyLogin":    "BwDb63pG8-cc-tr-sid-99427963",
			"proxyPassword": "7br85GkUF",
		})

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	err = in.SubmitFamilyCaptcha(s.Solution.GRecaptchaResponse)

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	err = in.AddUserToPlan()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

}
