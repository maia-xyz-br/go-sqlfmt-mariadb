package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt"
	"github.com/maia-xyz-br/go-sqlfmt-mariadb/sqlfmt/formatters"
)

var (
	list    = flag.Bool("l", false, "list files whose formatting differs from sqlfmt's")
	write   = flag.Bool("w", false, "write result to (source) file instead of stdout")
	doDiff  = flag.Bool("d", false, "display diffs instead of rewriting files")
	options = &formatters.Options{
		Padding:    "",
		Indent:     "  ",
		Newline:    "\n",
		Whitespace: " ",
	}
)

func init() {
	flag.StringVar(&options.Padding, "padding", "", "define a string to use for left-padding the output.")
	flag.StringVar(&options.Indent, "indent", "  ", "define a string to use for indentation.")
	flag.StringVar(&options.Newline, "newline", "\n", "define a string to use for line breaks.")
	flag.StringVar(&options.Whitespace, "whitespace", " ", "define a string to use as a whitespace between values.")
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())
	flag.Usage = usage
	flag.Parse()

	if flag.NArg() == 0 {
		if info, _ := os.Stdin.Stat(); !isPipeInput(info) {
			flag.Usage()
			return
		}
		if *write {
			log.Fatal("can not use -w while using pipeline")
		}
		if err := processFile("<standard input>", os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}

	for i := 0; i < flag.NArg(); i++ {
		path := flag.Arg(i)
		switch dir, errStat := os.Stat(path); {
		case errStat != nil:
			log.Fatal(errStat)
		case dir.IsDir():
			walkDir(path)
		default:
			if isGoFile(dir) {
				if err := processFile(path, nil, os.Stdout); err != nil {
					log.Fatal(err)
				}
			}
		}
	}
}

func usage() {
	_, _ = fmt.Fprintf(os.Stderr, "usage: sqlfmt [flags] [path ...]\n")
	flag.PrintDefaults()
}

func isPipeInput(info os.FileInfo) bool {
	return info.Mode()&os.ModeCharDevice == 0
}

func processFile(filename string, in io.Reader, out io.Writer) error {
	var src []byte
	var err error
	if in == nil {
		src, err = os.ReadFile(filename)
	} else {
		src, err = io.ReadAll(in)
	}
	if err != nil {
		return err
	}

	res, err := sqlfmt.FormatFile(filename, src, options)
	if err != nil {
		return err
	}

	if !bytes.Equal(src, res) {
		if *list {
			_, _ = fmt.Fprintln(out, filename)
		}
		if *write {
			if err := os.WriteFile(filename, res, 0644); err != nil {
				return err
			}
		}
		if *doDiff {
			data, errDiff := diff(src, res)
			if errDiff != nil {
				return errDiff
			}
			fmt.Printf("diff %s sqlfmt/%s\n", filename, filename)
			_, _ = out.Write(data)
		}
		if !*list && !*write && !*doDiff {
			if _, err := out.Write(res); err != nil {
				return err
			}
		}
	}
	return nil
}

func walkDir(path string) {
	_ = filepath.Walk(path, visitFile)
}

func isGoFile(info os.FileInfo) bool {
	name := info.Name()
	return !info.IsDir() && !strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".go")
}

func visitFile(path string, info os.FileInfo, err error) error {
	if err == nil && isGoFile(info) {
		err = processFile(path, nil, os.Stdout)
	}
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

func diff(b1, b2 []byte) ([]byte, error) {
	f1, errCreate := os.CreateTemp("", "sqlfmt")
	if errCreate != nil {
		return nil, errCreate
	}
	defer func() { _ = os.Remove(f1.Name()) }()
	defer func() { _ = f1.Close() }()

	f2, errCreate2 := os.CreateTemp("", "sqlfmt")
	if errCreate2 != nil {
		return nil, errCreate2
	}
	defer func() { _ = os.Remove(f2.Name()) }()
	defer func() { _ = f2.Close() }()

	_, _ = f1.Write(b1)
	_, _ = f2.Write(b2)

	data, errCommand := exec.Command("diff", "-u", f1.Name(), f2.Name()).CombinedOutput()
	if len(data) == 0 {
		return nil, errCommand
	}
	return data, nil
}
