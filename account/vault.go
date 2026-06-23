package account

import (
	"encoding/json"
	"errors"
	"learnPurple/encrypter"
	"learnPurple/output"
	"time"
)

type Vault struct {
	Accounts  []Account `json:"accounts"`
	UpdatedAt time.Time `json:"updated_at"`
}

type VaultWithDb struct {
	Vault
	db  DB
	enc encrypter.Encrypter
}

type DB interface {
	Read() ([]byte, error)
	Write([]byte)
}

func NewVault(db DB, enc encrypter.Encrypter) *VaultWithDb {
	vault, err := GetVault(db, enc)
	if err != nil {
		return &VaultWithDb{
			Vault: Vault{
				Accounts:  []Account{},
				UpdatedAt: time.Now(),
			},
			db:  db,
			enc: enc,
		}
	}
	return vault
}

func GetVault(db DB, enc encrypter.Encrypter) (*VaultWithDb, error) {
	f, err := db.Read()
	if err != nil {
		return nil, err
	}
	var vault Vault
	err = json.Unmarshal(f, &vault)
	if err != nil {
		return nil, err
	}
	return &VaultWithDb{
		Vault: vault,
		db:    db,
		enc:   enc,
	}, nil
}

func (th *Vault) ToJSON() ([]byte, error) {
	f, err := json.MarshalIndent(th, "", "  ")
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (th *VaultWithDb) AddAcc(acc Account) {
	th.Vault.Accounts = append(th.Vault.Accounts, acc)
	th.Vault.UpdatedAt = acc.UpdatedAt
	f, err := th.ToJSON()
	if err != nil {
		output.PrintError(err.Error())
	}
	th.db.Write(f)
}

func (th *VaultWithDb) FindAcc(url string) ([]Account, error) {
	var res []Account
	for _, acc := range th.Vault.Accounts {
		if acc.Url == url {
			res = append(res, acc)
		}
	}
	if len(res) == 0 {
		return res, errors.New("not found")
	}
	return res, nil
}

func (th *VaultWithDb) DelAcc(url string) error {
	var res []Account
	for _, acc := range th.Vault.Accounts {
		if acc.Url != url {
			res = append(res, acc)
		}
	}
	if len(res) != len(th.Vault.Accounts) {
		th.Vault.Accounts = res
		th.Vault.UpdatedAt = time.Now()
		f, err := th.ToJSON()
		if err != nil {
			output.PrintError(err.Error())
			return err
		}
		th.db.Write(f)
		return nil
	}
	return nil
}
