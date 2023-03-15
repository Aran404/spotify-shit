// package main

// import (
// 	auth "DiscordJoiner/Core/Auth"
// 	client "DiscordJoiner/Core/Client"
// 	generator "DiscordJoiner/Core/Gen"
// 	utils "DiscordJoiner/Core/Utils"
// 	"math/rand"
// 	"strconv"
// 	"strings"
// 	"sync"

// 	captcha "github.com/Aran404/GoCaptchaClients"
// )

// var (
// 	Config  generator.Config
// 	Proxies *utils.Iterator
// 	Wg      sync.WaitGroup
// 	Invite  string
// 	name    = "Member Booster"
// 	ownerid = "LCDmGSlZxE"
// 	version = "1.0"
// )

// var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

// func randSeq(n int) string {
// 	b := make([]rune, n)
// 	for i := range b {
// 		b[i] = letters[rand.Intn(len(letters))]
// 	}
// 	return string(b)
// }

// func init() {
// 	utils.Clear()

// 	Config = utils.LoadConfig("./config.json")

// 	auth.Api(name, ownerid, version)
// 	auth.Init()
// 	auth.License(Config.License)

// 	if !Config.Proxyless {
// 		Proxies = utils.NewFromFile("Data/proxies.txt")
// 	}

// 	Config.Fingerprinting.ChromeVersion = strings.Split(Config.Fingerprinting.ChromeVersion, ".")[0]
// }

// func createThread(proxy, invite string) {
// 	var (
// 		OS       string
// 		SechChUa string
// 	)
// 	_, details, tlsClient, err := client.NewTlsClient(proxy, true, 60)

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	userAgent := details["UserAgent"].(string)

// 	if strings.Contains(userAgent, "Chrome/") {
// 		SechChUa = strings.Split(strings.Split(userAgent, "Chrome/")[1], ".")[0]
// 	}

// 	if client.NotBlacklistedOS(userAgent) {
// 		if strings.Contains(userAgent, "Macintosh") {
// 			OS = "macOS"
// 		} else if strings.Contains(userAgent, "Windows") {
// 			OS = "Windows"
// 		}
// 	}

// 	in := generator.Instance{
// 		UserAgent: userAgent,
// 		SechChUa:  SechChUa,
// 		OS:        OS,
// 		Client:    tlsClient,
// 	}

// 	err = in.GetSession()

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	err = in.GetSession()

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	err = in.GetFingerprint()

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	err = in.GetCloudflareCookie()

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	username, password, email := randSeq(10), randSeq(10), randSeq(10)+"@gmail.com"

// 	_, err = in.TryRegister(username, email, password, `"`+invite+`"`, "2000-01-01")

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	client, err := captcha.NewClient(Config.APIKey, "capmonster")

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	// parsedProxy := strings.Split(proxy, ":")

// 	// port, _ := strconv.Atoi(parsedProxy[1])

// 	err = client.CreateTask(captcha.HCaptchaTask{
// 		Type:      "HCaptchaTaskProxyless",
// 		UserAgent: in.UserAgent,
// 		Url:       "https://discord.com/register",
// 		SiteKey:   "4c672d35-0701-42b2-88c3-78380b0db560",
// 		ProxyType: "https",
// 		// ProxyAddress:  parsedProxy[0],
// 		// ProxyPort:     port,
// 		// ProxyLogin:    parsedProxy[2],
// 		// ProxyPassword: parsedProxy[3],
// 	})

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	}

// 	solution := client.GetTaskResult(60)

// 	if solution.ErrorId != "" {
// 		utils.LogError("%v", solution.ErrorId)
// 		return
// 	}

// 	if solution.Error != nil {
// 		utils.LogError("%v", solution.Error)
// 		return
// 	}

// 	utils.LogSuccess("Solved Captcha in %v seconds.", solution.SolveTime.Seconds())

// 	register, err := in.Register(username, email, password, `"`+invite+`"`, "2000-01-01", solution.HcaptchaToken)

// 	if err != nil {
// 		utils.LogError("%v", err)
// 		return
// 	} else {
// 		utils.LogSuccess(register + "|" + password)
// 		utils.AppendLine("Data/tokens.txt", register)
// 		in.Token = register
// 	}
// }

// func main() {
// 	toCreate := utils.LogInput("How many tokens to create?")
// 	Invite = utils.LogInput("Which server do you want the tokens to join?")

// 	if strings.Contains(Invite, ".gg/") {
// 		Invite = strings.Split(Invite, ".gg/")[1]
// 	} else if strings.Contains(Invite, "invite/") {
// 		Invite = strings.Split(Invite, "invite/")[1]
// 	}

// 	Amount, _ := strconv.Atoi(toCreate)

// 	guard := make(chan struct{}, Config.Threads)

// 	for i := 0; i < Amount; i++ {
// 		var Proxy string

// 		_ = Proxy

// 		if !Config.Proxyless {
// 			Proxy = Proxies.Next()
// 		}

// 		Wg.Add(1)

// 		guard <- struct{}{}
// 		go func() {
// 			createThread(Proxy, Invite)
// 			Wg.Done()
// 			<-guard
// 		}()
// 	}

// 	Wg.Wait()
// }

package main

import (
	client "DiscordJoiner/Core/Client"
	generator "DiscordJoiner/Core/Gen"
	utils "DiscordJoiner/Core/Utils"
	"fmt"
	"log"
	"strings"

	captcha "github.com/2captcha/2captcha-go"
)

func main() {
	var (
		OS       string
		SechChUa string
	)
	_, details, tlsClient, err := client.NewTlsClient("", true, 60)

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

	in := generator.Instance{
		UserAgent: userAgent,
		SechChUa:  SechChUa,
		OS:        OS,
		Client:    tlsClient,
		Email:     "pigax49629@rolenot.com",
		Password:  "Aranontop11@@",
		Username:  "aranontop1",
	}

	err = in.CreateSession()

	if err != nil {
		utils.LogError("%v", err)
		return
	}
	client := captcha.NewClient("a5e50491f14cbd1039dd69f812276de3")
	cap := captcha.ReCaptcha{
		SiteKey:   "6LfCVLAUAAAAALFwwRnnCJ12DalriUGbj8FW_J39",
		Url:       "https://accounts.spotify.com/en/login",
		Version:   "v3",
		Action:    "accounts/login",
		Score:     0.8,
		userAgent: in.UserAgent,
	}
	code, err := client.Solve(cap.ToRequest())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(code)
	err = in.Login(code)

	if err != nil {
		utils.LogError("%v", err)
		return
	}
}
