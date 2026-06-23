package cloud

import "fmt"

type CloudDB struct {
	url string
}

func NewCloudDB(url string) *CloudDB {
	return &CloudDB{
		url: url,
	}
}

func (th *CloudDB) Read() ([]byte, error) {
	return []byte{}, nil
}

func (th *CloudDB) Write(content []byte) {
	fmt.Println(string(content))
}
