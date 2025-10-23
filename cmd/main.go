package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"unix_cut_lite/internal/domain"
	"unix_cut_lite/internal/usecase"
	"unix_cut_lite/internal/utils"

	"github.com/spf13/pflag"
)

func main() {
	// flags init
	fieldList := pflag.StringP("fields", "f", "", "Select for printing only the fields listed in field-list.")
	delimiter := pflag.StringP("delimiter", "d", "", "With -f, use the first byte of input_delim_byte as the input fields separator (default is TAB).")
	onlyDelimited := pflag.BoolP("only-delimited", "s", false, "For -f, do not print lines that do not contain the field separator character.")
	pflag.Parse()

	if *fieldList == "" {
		fmt.Fprintln(os.Stderr, utils.WrapError(domain.ErrFieldsNotSpecified))
		os.Exit(1)
	}

	var delimByte byte = '\t'
	pflag.Visit(func(f *pflag.Flag) {
		if f.Name == "delimiter" {
			s, err := strconv.Unquote(*delimiter)
			if err != nil {
				s = *delimiter
			}
			if len(s) != 1 {
				fmt.Fprintln(os.Stderr, utils.WrapError(domain.ErrDelimIsNotSingleChar))
				os.Exit(1)
			}
			delimByte = s[0]
		}
	})

	opts := domain.CutOptions{
		FieldList:     *fieldList,
		Delimiter:     delimByte,
		OnlyDelimited: *onlyDelimited,
	}

	args := pflag.Args()

	var input string
	if len(args) == 0 {
		// Читаем из stdin если файлы не указаны
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, utils.WrapError(err))
			os.Exit(1)
		}
		input = string(b)
	} else {
		// Читаем из файла
		file, err := os.Open(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, utils.WrapError(err))
			os.Exit(1)
		}
		defer utils.CloseOrPanic(file)

		b, err := io.ReadAll(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, utils.WrapError(err))
			os.Exit(1)
		}
		input = string(b)
	}

	result, err := usecase.Cut(input, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, utils.WrapError(err))
		os.Exit(1)
	}

	if result != "" {
		fmt.Println(result)
	}
}
