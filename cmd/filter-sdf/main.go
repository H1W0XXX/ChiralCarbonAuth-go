package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"chiralCarbonAuth/internal/app"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("用法: filter-sdf <input.sdf> <output.sdf>")
		os.Exit(1)
	}
	inPath, outPath := os.Args[1], os.Args[2]

	if err := filterSDF(inPath, outPath); err != nil {
		fmt.Println("过滤失败:", err)
		os.Exit(1)
	}
	fmt.Println("过滤完成，输出:", outPath)
}

func filterSDF(inPath, outPath string) error {
	inFile, err := os.Open(inPath)
	if err != nil {
		return err
	}
	defer inFile.Close()

	outFile, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer outFile.Close()
	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	reader := bufio.NewReader(inFile)
	var (
		molBuf bytes.Buffer
		total  int
		kept   int
	)

	writeMol := func(molStr string) error {
		if strings.TrimSpace(molStr) == "" {
			return nil // 忽略空块
		}
		total++
		mol, err := app.ParseMolString(molStr)
		if err != nil {
			return nil // 跳过坏分子
		}
		app.Hydrogenate(mol)
		chiral := app.GetMoleculeChiralCarbons(mol)
		if len(chiral) == 0 {
			return nil // 无手性碳，跳过
		}
		cols, rows := app.AutoGrid(len(chiral))
		if cols == 0 || rows == 0 || cols*rows < 5 {
			return nil // 区域数少于 5，丢弃
		}
		if _, err := writer.WriteString(molStr); err != nil {
			return err
		}
		if !strings.HasSuffix(molStr, "\n") {
			if _, err := writer.WriteString("\n"); err != nil {
				return err
			}
		}
		if _, err := writer.WriteString("$$$$\n"); err != nil {
			return err
		}
		kept++
		return nil
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		if strings.TrimSpace(line) == "$$$$" {
			if err := writeMol(molBuf.String()); err != nil {
				return err
			}
			molBuf.Reset()
		} else {
			molBuf.WriteString(line)
		}
		if err == io.EOF {
			if strings.TrimSpace(molBuf.String()) != "" {
				if err := writeMol(molBuf.String()); err != nil {
					return err
				}
			}
			break
		}
	}

	fmt.Printf("总分子: %d, 保留: %d, 过滤: %d\n", total, kept, total-kept)
	return nil
}
