package joiner

import (
	"fmt"
	"math/rand"
	"time"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) AddHeaders(common bool, headers map[string]string, req *http.Request) {
	if common {
		for k, v := range map[string]string{
			`accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
			`accept-language`:           `en-US,en`,
			`dnt`:                       `1`,
			`sec-ch-ua-mobile`:          `?0`,
			`sec-fetch-dest`:            `document`,
			`sec-fetch-mode`:            `navigate`,
			`sec-fetch-site`:            `none`,
			`sec-fetch-user`:            `?1`,
			`upgrade-insecure-requests`: `1`,
			`user-agent`:                in.UserAgent,
		} {
			req.Header.Set(k, v)
		}
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	if in.OS != "" {
		req.Header.Set(`sec-ch-ua-platform`, `"`+in.OS+`"`)
	}

	if in.SechChUa != "" {
		req.Header.Set("sec-ch-ua", `"Not?A_Brand";v="8", "Chromium";v="`+in.SechChUa+`", "Google Chrome";v="`+in.SechChUa+`"`)
	}
}

func Ok(n int) bool {
	for _, v := range []int{200, 201, 204} {
		if v == n {
			return true
		}
	}

	return false
}

func (in Instance) RandomDob() string {
	rand.Seed(time.Now().UTC().UnixNano())

	year := rand.Intn(20) + 1980
	day := rand.Intn(27)
	month := rand.Intn(12)

	return fmt.Sprintf("%d-%02d-%02d", year, month, day)
}
