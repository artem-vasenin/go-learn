// Читаем данные из файла и возвращаем их
package files

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

func OpenFile(fname string) (*os.File, error) {
	fmt.Println("OpenFile func")
	return os.Open(fname)
}

func CloseFile(f *os.File) {
	fmt.Println("CloseFile func")
	f.Close()
}

// GetStrings Взять из файла список строк
// list, err := files.GetStrings(args[0])
func GetStrings(f *os.File) ([]string, error) {
	var res []string
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		if scan.Err() != nil {
			return nil, scan.Err()
		}
		res = append(res, scan.Text())
	}
	return res, nil
}

// SortMap сортировка мапы по ключам и вывод данных
// files.SortMapAndShow(persons, 1, "%20s: (%d)\n")
func SortMapAndShow(data map[string]int, mode int, f string) error {
	if len(data) < 2 {
		return nil
	}
	names := []string{}
	for k := range data {
		names = append(names, k)
	}
	sort.Strings(names)
	if mode == -1 {
		for i := len(names) - 1; i >= 0; i-- {
			fmt.Printf(f, names[i], data[names[i]])
		}
	} else {
		for _, k := range names {
			fmt.Printf(f, k, data[k])
		}
	}
	return nil
}

// GetData тут возвращаем массив из 7 значений
// meat, err := files.GetData("files/data_meat.txt")
func GetData(fname string) ([]float64, error) {
	var res []float64
	f, err := os.Open(fname)
	if err != nil {
		return nil, err
	}
	scan := bufio.NewScanner(f)
	for scan.Scan() {
		num, err := strconv.ParseFloat(scan.Text(), 64)
		if err != nil {
			return nil, err
		}
		res = append(res, num)
	}
	err = f.Close()
	if err != nil {
		return nil, err
	}
	if scan.Err() != nil {
		return nil, scan.Err()
	}
	return res, nil
}

// GetDataFromArgs тут возвращаем массив не из файла а из аргументов
// meat, err := files.GetDataFromArgs(os.Args[1:])
func GetDataFromArgs(lst []string) ([]float64, error) {
	var res []float64
	for _, v := range lst {
		num, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return nil, err
		}
		res = append(res, num)
	}
	return res, nil
}

// Avg вычисляем среднее число
func Avg(nums []float64) float64 {
	var avg float64
	for _, v := range nums {
		avg += v
	}
	return avg / float64(len(nums))
}

// ReportPanic Восстановление при панике и паника после восстановления если значение не является типом Errror
// defer files.ReportPanic()
func ReportPanic() {
	p := recover()
	if p == nil {
		return
	}
	err, ok := p.(error)
	if ok {
		fmt.Println(err)
	} else {
		panic(p)
	}
}

// ReadDir Рекурсивная функция чтения каталога и подкаталогов с файлами
// files.ReadDir(args[0])
func ReadDir(ptch string) {
	fmt.Println(ptch)
	lst, err := os.ReadDir(ptch)
	if err != nil {
		panic(err)
	}
	for _, v := range lst {
		fpath := filepath.Join(ptch, v.Name())
		if v.IsDir() {
			ReadDir(fpath)
		} else {
			fmt.Println(fpath)
		}
	}
}
