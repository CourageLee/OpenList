package _115_open

import (
	"net/url"
	"strconv"
	"time"
)

// do others that not defined in Driver interface

func (d *Open115) extractExpiration(rawUrl string) time.Duration {
	const MaxExpiration = 30 * time.Minute
	parse, err := url.Parse(rawUrl)
	if err != nil {
		return 0
	}
	query := parse.Query()
	t := query.Get("t")
	expirationTimestamp, err1 := strconv.ParseInt(t, 10, 64)
	if err1 != nil {
		return 0
	}
	expirationTime := time.Unix(expirationTimestamp, 0)
	expiration := time.Until(expirationTime)
	if expiration > MaxExpiration {
		return MaxExpiration
	}
	if expiration < 0 {
		return 0
	}
	return expiration
}
