package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
)

func FileTableUnique() {
	infp := os.Args[2]
	col := sI(os.Args[3])
	var outfp string
	if len(os.Args) >= 5 {
		outfp = os.Args[4]
	} else {
		outfp = infp
	}
	inf, infe := os.OpenFile(infp, os.O_RDONLY, 0666)
	if infe != nil {
		fmt.Println(infe)
		return
	}
	bf := bufio.NewReader(inf)
	itemm := make(map[string]bool)
	items := []string{}
	for {
		bf, be := bf.ReadBytes('\n')
		if be != nil {
			break
		}
		item := str(bf, "\r\n")
		row := ssp(item, "\t")
		if col < len(row) {
			rv := row[col]
			if itemm[rv] == false {
				items = append(items, item)
				itemm[rv] = true
			}
		}
	}
	inf.Close()
	if outfp == infp {
		os.Rename(infp, infp+".wu.备份")
	}
	outf, outfe := os.OpenFile(outfp, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
	if outfe != nil {
		fmt.Println(outfe)
		return
	}
	for _, item := range items {
		outf.Write(U1(item + "\n"))
	}
	outf.Close()
	os.Remove(infp + ".wu.备份")
	fmt.Println("排重处理完毕,共有", len(items))
}

func FileTableSortUnique() {
	infp := os.Args[2]
	col := sI(os.Args[3])
	var outfp string
	if len(os.Args) >= 5 {
		outfp = os.Args[4]
	} else {
		outfp = infp
	}
	inf, infe := os.OpenFile(infp, os.O_RDONLY, 0666)
	if infe != nil {
		fmt.Println(infe)
		return
	}
	bf := bufio.NewReader(inf)
	itemm := make(map[string]int)
	items := []s{}
	for {
		bf, be := bf.ReadBytes('\n')
		if be != nil {
			break
		}
		item := str(bf, "\r\n")
		row := ssp(item, "\t")
		if col < len(row) {
			if itemm[row[col]] == 0 {
				items = append(items, item)
				itemm[row[col]] = len(items) - 1
			}
		}
	}
	inf.Close()
	if outfp == infp {
		os.Rename(infp, infp+".wu.备份")
	}
	outf, outfe := os.OpenFile(outfp, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
	if outfe != nil {
		fmt.Println(outfe)
		return
	}
	itemks := []string{}
	for k, _ := range itemm {
		itemks = append(itemks, k)
	}
	sort.Strings(itemks)
	for _, itemk := range itemks {
		item := items[itemm[itemk]]
		outf.Write(U1(item + "\n"))
	}
	outf.Close()

	os.Remove(infp + ".wu.备份")
	fmt.Println("排重排序处理完毕,共有", len(items))
}

func FileTableRegexMatchDelete() {
	regex := os.Args[2]
	re, ree := regexp.Compile(regex)
	if ree != nil {
		fmt.Println(ree)
		return
	}
	infp := os.Args[3]
	col := sI(os.Args[4])
	var outfp string
	if len(os.Args) >= 6 {
		outfp = os.Args[5]
	} else {
		outfp = infp
	}
	inf, infe := os.OpenFile(infp, os.O_RDONLY, 0666)
	if infe != nil {
		fmt.Println(infe)
		return
	}
	bf := bufio.NewReader(inf)
	itemm := make(map[string]bool)
	items := []string{}
	for {
		bf, be := bf.ReadBytes('\n')
		if be != nil {
			break
		}
		item := str(bf, "\r\n")
		row := ssp(item, "\t")
		if col < len(row) {
			if !re.MatchString(row[col]) {
				items = append(items, item)
				itemm[item] = true
			}
		}
	}
	inf.Close()
	if outfp == infp {
		os.Rename(infp, infp+".wu.备份")
	}
	outf, outfe := os.OpenFile(outfp, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
	if outfe != nil {
		fmt.Println(outfe)
		return
	}
	for _, item := range items {
		outf.Write(U1(item + "\n"))
	}
	outf.Close()
	os.Remove(infp + ".wu.备份")
	fmt.Println("移除匹配条目处理完毕,共有", len(items))
}

func FileTableRegexMatchReserve() {
	regex := os.Args[2]
	re, ree := regexp.Compile(regex)
	if ree != nil {
		fmt.Println(ree)
		return
	}
	infp := os.Args[3]
	col := sI(os.Args[4])
	var outfp string
	if len(os.Args) >= 6 {
		outfp = os.Args[5]
	} else {
		outfp = infp
	}
	inf, infe := os.OpenFile(infp, os.O_RDONLY, 0666)
	if infe != nil {
		fmt.Println(infe)
		return
	}
	bf := bufio.NewReader(inf)
	itemm := make(map[string]bool)
	items := []string{}
	for {
		bf, be := bf.ReadBytes('\n')
		if be != nil {
			break
		}
		item := str(bf, "\r\n")
		row := ssp(item, "\t")
		if col < len(row) {
			if re.MatchString(row[col]) {
				items = append(items, item)
				itemm[item] = true
			}
		}
	}
	inf.Close()
	if outfp == infp {
		os.Rename(infp, infp+".wu.备份")
	}
	outf, outfe := os.OpenFile(outfp, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
	if outfe != nil {
		fmt.Println(outfe)
		return
	}
	for _, item := range items {
		outf.Write(U1(item + "\n"))
	}
	outf.Close()
	os.Remove(infp + ".wu.备份")
	fmt.Println("移除匹配条目处理完毕,共有", len(items))
}

func FileTableStatItemCount() {
	infp := os.Args[2]
	col := sI(os.Args[3])
	var outfp string
	if len(os.Args) >= 6 {
		outfp = os.Args[5]
	} else {
		outfp = infp + "." + Is(col) + ".条目统计"
	}
	inf, infe := os.OpenFile(infp, os.O_RDONLY, 0666)
	if infe != nil {
		fmt.Println(infe)
		return
	}
	bf := bufio.NewReader(inf)
	itemm := make(map[string]int)
	items := []string{}
	for {
		bf, be := bf.ReadBytes('\n')
		if be != nil {
			break
		}
		item := str(bf, "\r\n")
		row := ssp(item, "\t")
		if col < len(row) {
			itemm[row[col]] += 1
		}
	}
	inf.Close()
	for k, _ := range itemm {
		items = append(items, k)
	}
	sort.Strings(items)
	outf, outfe := os.OpenFile(outfp, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
	if outfe != nil {
		fmt.Println(outfe)
		return
	}
	for _, item := range items {
		outf.Write(U1(item + "\t" + Is(itemm[item]) + "\n"))
	}
	outf.Close()
}
