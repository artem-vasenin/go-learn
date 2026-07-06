package link

import (
	"math/rand"

	"gorm.io/gorm"
)

type Link struct {
	gorm.Model
	Url  string `json:"url"`
	Hash string `json:"hash" gorm:"uniqueIndex"`
}

func NewLink(url string) *Link {
	return &Link{
		Url:  url,
		Hash: genHash(10),
	}
}

func genHash(n int) string {
	var rs = []rune("qwertyuiopasdfghjklzxcvbnmQWERTYUIOPASDFGHJKLZXCVVBNM")
	b := make([]rune, n)
	for i := range b {
		b[i] = rs[rand.Intn(len(rs))]
	}
	return string(b)
}
