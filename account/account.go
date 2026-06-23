package account

import (
	"errors"
	"learnPurple/encrypter"
	"learnPurple/files"
	"learnPurple/output"
	"math/rand/v2"
	"net/url"
	"time"
)

type Account struct {
	Login     string    `json:"login"`
	Passwd    string    `json:"passwd"`
	Url       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewAcc(login, passwd, uri string) (*Account, error) {
	_, err := url.ParseRequestURI(uri)
	if err != nil {
		return nil, errors.New("Invalid URL")
	}
	if login == "" || len(login) < 2 {
		return nil, errors.New("Invalid login")
	}
	accTS := Account{
		Login:     login,
		Url:       uri,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if passwd != "" && len(passwd) > 6 {
		accTS.Passwd = passwd
	} else {
		accTS.genPsw(26)
	}
	vault := NewVault(files.NewJsonDB("file.json"), *encrypter.NewEnc())
	vault.AddAcc(accTS)

	return &accTS, nil
}

func (th *Account) Draw() {
	output.PrintSuccess("==============================================")
	output.PrintSuccess("Login: " + (*th).Login)
	output.PrintInfo("Password: " + (*th).Passwd)
	output.PrintWarning("URL: " + (*th).Url)
	output.PrintInfo("Created: " + (*th).CreatedAt.Format("2006-01-02 15:04:05"))
	output.PrintInfo("Updated: " + (*th).UpdatedAt.Format("2006-01-02 15:04:05"))
	output.PrintSuccess("==============================================")
}

func (th *Account) genPsw(n int) {
	letters := []rune(`qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVBNM1234567890!@#$%^&*()-_=+`)
	res := make([]rune, n)
	for k := range res {
		res[k] = letters[rand.IntN(len(letters))]
	}
	(*th).Passwd = string(res)
}

func (th *Account) GetInfo() map[string]string {
	return map[string]string{
		"login":   th.Login,
		"passwd":  th.Passwd,
		"url":     th.Url,
		"created": th.CreatedAt.Format("2006-01-02 15:04:05"),
		"updated": th.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (th *Account) GetStr() string {
	return "login: " + th.Login + ", passwd: " + th.Passwd + ", url: " + th.Url + ", createdAt: " + th.CreatedAt.Format("2006-01-02 15:04:05")
}
