package files

import (
	"learnPurple/output"
	"os"
)

type JsonDB struct {
	fileName string
}

func NewJsonDB(fileName string) *JsonDB {
	return &JsonDB{
		fileName: fileName,
	}
}

func (th *JsonDB) Read() ([]byte, error) {
	data, err := os.ReadFile(th.fileName)
	if err != nil {
		output.PrintError(err.Error())
		return nil, err
	}
	return data, nil
}

func (th *JsonDB) Write(content []byte) {
	f, err := os.Create(th.fileName)
	if err != nil {
		output.PrintError(err.Error())
		return
	}
	defer f.Close()
	_, err = f.Write(content)
	if err != nil {
		output.PrintError(err.Error())
		return
	}
}
