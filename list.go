package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
)

func listuni() {
	infp := os.Args[2]
	var outfp string
	if len(os.Args) >= 4 {
		outfp = os.Args[3]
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
		item := str(bf, "\r\n\t")
		if itemm[item] == false {
			items = append(items, item)
			itemm[item] = true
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

func listsortuni() {
	infp := os.Args[2]
	var outfp string
	if len(os.Args) >= 4 {
		outfp = os.Args[3]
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
	for {
		bf, be := bf.ReadBytes('\n')
		if be != nil {
			break
		}
		itemm[str(bf, "\r\n\t")] = true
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
	items := []string{}
	for k, _ := range itemm {
		items = append(items, k)
	}
	sort.Strings(items)
	for _, item := range items {
		outf.Write(U1(item + "\n"))
	}
	outf.Close()
	os.Remove(infp + ".wu.备份")
	fmt.Println("排重排序处理完毕,共有", len(items))
}

func listrm() {
	regex := os.Args[2]
	re, ree := regexp.Compile(regex)
	if ree != nil {
		fmt.Println(ree)
		return
	}
	infp := os.Args[3]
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
		item := str(bf, "\r\n\t")
		if itemm[item] == false {
			if !re.MatchString(item) {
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

func listreserve() {
	regex := os.Args[2]
	re, ree := regexp.Compile(regex)
	if ree != nil {
		fmt.Println(ree)
		return
	}
	infp := os.Args[3]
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
		item := str(bf, "\r\n\t")
		if itemm[item] == false {
			if re.MatchString(item) {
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

func liststat() {
	infp := os.Args[2]
	var outfp string
	if len(os.Args) >= 4 {
		outfp = os.Args[3]
	} else {
		outfp = infp + ".条目统计"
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
		item := str(bf, "\r\n\t")
		itemm[item] += 1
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
