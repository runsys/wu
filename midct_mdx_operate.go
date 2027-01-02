package main

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func mdx_source_rewrite() {
	//if os.Args[1] == "mdx_source_rewrite" {
	//`<img src='data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAMAAAAoyzS7AAAAGXRFWHRTb2Z0d2FyZQBBZG9iZSBJbWFnZVJlYWR5ccllPAAAAAZQTFRF9fX1AAAA0VQI3QAAAAxJREFUeNpiYAAIMAAAAgABT21Z4QAAAABJRU5ErkJggg=='/>data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAMAAAAoyzS7AAAAGXRFWHRTb2Z0d2FyZQBBZG9iZSBJbWFnZVJlYWR5ccllPAAAAAZQTFRF9fX1AAAA0VQI3QAAAAxJREFUeNpiYAAIMAAAAgABT21Z4QAAAABJRU5ErkJggg==。
	inmdx := os.Args[2]
	outmdx := os.Args[3]

	fmt.Println("inmdx", inmdx)
	fmt.Println("outmdx", outmdx)

	var outf *os.File
	var oute error
	outf, oute = os.OpenFile(outmdx, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if oute != nil {
		panic(oute)
	}

	var inf *os.File
	var srce error
	inf, srce = os.OpenFile(inmdx, os.O_RDONLY, 0666)
	if srce != nil {
		panic(srce)
	}
	buf := make([]byte, 128*1024*1024)
	bufbeg := i8(0)
	ed, ede := inf.Seek(0, os.SEEK_END)
	if ede != nil {
		E(ede)
	}
	inf.Seek(0, os.SEEK_SET)

	var replace_find, replace_with, replaceall_find, replaceall_with []string
	var regexreplace_find []*regexp.Regexp
	var regexreplace_with []string
	var stdmdxurl_regexfindf []*regexp.Regexp
	for ai, arg := range os.Args[3:] {
		switch arg {
		case "replace":
			replace_find = append(replace_find, os.Args[3+ai+1])
			replace_with = append(replace_with, os.Args[3+ai+2])
			if os.Args[3+ai+2] == "<empty>" {
				replace_with[len(replace_with)-1] = ""
			}
		case "replaceall":
			replaceall_find = append(replaceall_find, os.Args[3+ai+1])
			replaceall_with = append(replaceall_with, os.Args[3+ai+2])
			if os.Args[3+ai+2] == "<empty>" {
				replaceall_with[len(replaceall_with)-1] = ""
			}
		case "regexreplace":
			regexreplace_find = append(regexreplace_find, regexp.MustCompile(os.Args[3+ai+1]))
			regexreplace_with = append(regexreplace_with, os.Args[3+ai+2])
			if os.Args[3+ai+2] == "<empty>" {
				regexreplace_with[len(regexreplace_with)-1] = ""
			}
		case "stdmdxurlreplace":
			stdmdxurl_regexfindf = append(stdmdxurl_regexfindf, regexp.MustCompile(os.Args[3+ai+1]))
		}
	}

	cttbeg := i8(0)
	//re1:=regexp.MustCompile("(?ism)(\\s*\\n\\s*)+")
	//re2:=regexp.MustCompile("(?ism)[ \t]{2,}")
	cnt := 0
	for i := i8(0); i < ed; {
		rded := i8(128 * 1024 * 1024)
		if ed-i < rded-bufbeg {
			rded = bufbeg + (ed - i)
		}
		rdn, rde := inf.Read(buf[bufbeg:rded])
		if rde != nil || rdn == 0 {
			fmt.Println("rde", rde, "rdn", rdn)
			break
		}
		i += i8(rdn)
		rdn2 := bufbeg + i8(rdn)
		for {
			bi := zi(buf[cttbeg:rdn2], "\r\n</>\r\n")
			if bi != -1 {
				//fmt.Println("bi ,cttbeg,rdn2", bi, cttbeg, rdn2)
				ctt := ztr(buf[cttbeg:cttbeg+i8(bi)], "\t\r\n")
				titi := zi(ctt, "\n")
				if titi == -1 {
					pos, pose := outf.Seek(0, os.SEEK_CUR)
					fmt.Println("0out cur pos,pose", pos, pose, "i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg, "ed", ed)
					copy(buf, buf[cttbeg:rdn2])
					bufbeg = rdn2 - cttbeg
					cttbeg = 0
					fmt.Println("0out cur pos,pose", pos, pose, "i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg, "ed", ed)
					//fmt.Println(string(buf[:bufbeg]))
					break
					//E("查找标题结尾换行错误")
				} else {
					body := ztrs(ctt[titi+1:])
					tit := ztr(ctt[:titi], "\r\n\t")
					if s(tit) != " " {
						tit = ztrs(ctt[:titi])
					}
					if s(tit) == "" {
						tit = U1(" ")
					}
					outf.Write(tit)
					outf.Write(U1("\r\n"))
					for rpi, rpf := range replace_find {
						body = bytes.Replace(body, U1(rpf), U1(replace_with[rpi]), 1)
					}
					for rpai, rpaf := range replaceall_find {
						body = bytes.Replace(body, U1(rpaf), U1(replaceall_with[rpai]), -1)
					}
					for rrfi, rrf := range regexreplace_find {
						body = zrexi(body, rrf, regexreplace_with[rrfi], -1)
					}
					if len(stdmdxurl_regexfindf) > 0 {
						for _, rrf := range stdmdxurl_regexfindf {
							bodyn := U1{}
							bodypre := 0
							maes := rrf.FindAllSubmatchIndex(body, -1)
							for _, ma := range maes {
								un := urlde(s(body[ma[2]:ma[3]]))
								bodyn = append(bodyn, body[bodypre:ma[2]]...)
								bodyn = append(bodyn, U1(un)...)
								bodypre = ma[3]
							}
							bodyn = append(bodyn, body[bodypre:]...)
							body = bodyn
						}
					}

					outf.Write(body)
					outf.Write(U1("\r\n</>\r\n"))
					cnt += 1
					if cnt%100000 == 0 {
						fmt.Println("count", cnt)
					}
					cttbeg2 := i8(zi(buf[cttbeg+i8(bi)+2:], "\n"))
					if cttbeg2 != -1 {
						cttbeg = cttbeg + i8(bi) + 2 + cttbeg2 + 1
					} else {
						pos, pose := outf.Seek(0, os.SEEK_CUR)
						fmt.Println("1out cur pos,pose", pos, pose, "i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg)
						copy(buf, buf[cttbeg+i8(bi)+3:rdn2])
						bufbeg = rdn2 - i8(cttbeg+i8(bi)+3)
						cttbeg = 0
						fmt.Println("1out cur pos,pose", pos, pose, "i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg)
						//fmt.Println(string(buf[:bufbeg]))

						break
					}
				}
			} else {
				pos, pose := outf.Seek(0, os.SEEK_CUR)
				fmt.Println("2out cur pos,pose", pos, pose, "i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg)
				copy(buf, buf[cttbeg:rdn2])
				bufbeg = rdn2 - cttbeg
				cttbeg = 0
				fmt.Println("2out cur pos,pose", pos, pose, "i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg)
				//fmt.Println(string(buf[:bufbeg]))
				break
			}
		}
	}
	fmt.Println("count", cnt)
	inf.Close()
	outf.Close()
	fmt.Println("总共写入", cnt)
	return
}
func mdx_source_unique() {
	//if os.Args[1] == "mdx_source_unique" {
	var srcf *os.File
	var srce error
	var aibeg int = 2
	if os.Args[2] == "output" {
		srcf, srce = os.OpenFile(os.Args[3], os.O_RDWR|os.O_CREATE, 0666)
		aibeg = 4
	} else {
		srcf, srce = os.OpenFile("mdx词典数据唯一化"+ds(now().UnixNano())+".txt", os.O_RDWR|os.O_CREATE, 0666)
	}
	if srce != nil {
		panic(srce)
	}
	srcf.Seek(0, os.SEEK_END)
	titctt := make(map[string][]byte)
	nlre := regexp.MustCompile("[ \t\r\n]*[\n][ \t\r\n]*")
	cnt := 0
	fien := 0
	for ai := aibeg; ai < len(os.Args); ai += 1 {
		arg := os.Args[ai]
		if fie(arg) == false {
			fmt.Println(arg, "路径没有找到")
			fien += 1
		}
	}
	if fien > 0 {
		return
	}
	fmt.Println("要处理数量:", len(os.Args[aibeg:]))
	for ai := aibeg; ai < len(os.Args); ai += 1 {
		arg := os.Args[ai]
		ctt := fir(arg)
		ctt = bytes.Trim(ctt, " \r\n\t")
		ctt = append(ctt, '\n')
		cs := string(ctt)
		pre := 0
		dictname := arg
		dni := strings.LastIndexAny(dictname, "/\\")
		if dni != -1 {
			dictname = dictname[dni+1:]
		}
		if regexp.MustCompile("[0123456789().abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_ \t\r\n-]+").MatchString(dictname) {
			dni = strings.LastIndexAny(dictname, ".")
			if dni != -1 {
				dictname = dictname[:dni]
			}
		} else {
			dictname = strings.Trim(dictname, "0123456789().abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_ \t\r\n-")
		}
		for {
			edi := strings.Index(cs[pre:], "\r\n</>\r\n")
			if edi == -1 {
				last := strings.Trim(cs[pre:], " <>/\r\n\t.()")
				if !(strings.Index(last, "新日汉大辞典") != -1 || strings.Index(last, "国际标准汉字大字典") != -1) {
					it := strings.Trim(last, "\r\n")
					if it != "" {
						ti := strings.Index(it, "\n")
						if ti == -1 {
							fmt.Println(len(it), it, "arg", arg, U1(it))
						}
						if ti != -1 {
							tit := strings.Trim(it[:ti], "\r\t\n ")
							if tit == "" {
								tit = " "
							}
							if tit != "" {
								ctt := strings.Trim(it[ti+1:], " \t\r\n")
								ctt = nlre.ReplaceAllString(ctt, "\r\n")
								if bytes.Index(titctt[tit], U1(ctt)) == -1 {
									if strings.Index(dictname, "158本") == -1 {
										titctt[tit] = append(titctt[tit], []byte("<h3>《"+dictname+"》</h3>"+ctt+"\r\n")...)
									} else {
										titctt[tit] = append(titctt[tit], []byte(ctt+"\r\n")...)
									}
								}
							}
						}
					}
				}
				break
			} else {
				//fmt.Println(pre, edi+2)
				if !(strings.Index(cs[pre:pre+edi+2], "新日汉大辞典") != -1 || strings.Index(cs[pre:pre+edi+2], "国际标准汉字大字典") != -1) {
					it := strings.Trim(cs[pre:pre+edi+2], "\r\n")
					if it != "" {
						ti := strings.Index(it, "\n")
						if ti == -1 {
							fmt.Println(len(it), it, "arg", arg, U1(it))
						}
						if ti != -1 {
							tit := strings.Trim(it[:ti], "\r\t\n ")
							if tit == "" {
								tit = " "
							}
							if tit != "" {
								ctt := strings.Trim(it[ti+1:], " \t\r\n")
								ctt = nlre.ReplaceAllString(ctt, "\r\n")
								if bytes.Index(titctt[tit], U1(ctt)) == -1 {
									if strings.Index(dictname, "158本") == -1 {
										titctt[tit] = append(titctt[tit], []byte("<h3>《"+dictname+"》</h3>"+ctt+"\r\n")...)
									} else {
										titctt[tit] = append(titctt[tit], []byte(ctt+"\r\n")...)
									}
								}
							}
						}
					}
				}
				cnt += 1
				if cnt%100000 == 0 {
					fmt.Println("count", cnt, pre, pre+edi+7)
				}
				pre = pre + edi + 7
			}
		}
		//srcf.Write(ctt)
	}
	fmt.Println("唯一化完成,共有:", len(titctt))
	for k, v := range titctt {
		k = strings.Trim(k, " \r\n\t")
		if k == "" {
			continue
		}
		if strings.Index(s(v), "ing ♥ these ♥ friggin ♥ hearts ♥ everywhere.♥♥♥♥♥♥♥♥<br />♥ ♥ ♥ ♥ <br />♥ ♥ ♥ ♥</span></p></li></ul></div>") == -1 {
			srcf.Write(U1(k + "\r\n" + s(v) + "</>\r\n"))
		}
	}
	srcf.Close()
	return
}
func mdx_source_append() {
	//else if os.Args[1] == "mdx_source_append" {
	srcf, srce := os.OpenFile(os.Args[2], os.O_RDWR|os.O_CREATE, 0666)
	if srce != nil {
		panic(srce)
	}
	srcf.Seek(0, os.SEEK_END)
	nlre := regexp.MustCompile("[ \t\r\n]*[\n][ \t\r\n]*")
	cnt := 0
	var add_prefix, add_suffix, rename_space, replace_find, replace_with, replaceall_find, replaceall_with string
	for ai, arg := range os.Args[3:] {
		switch arg {
		case "add_prefix":
			add_prefix = os.Args[3+ai+1]
		case "add_suffix":
			add_suffix = os.Args[3+ai+1]
		case "rename_space":
			rename_space = os.Args[3+ai+1]
		case "replace":
			replace_find = os.Args[3+ai+1]
			replace_with = os.Args[3+ai+2]
			if replace_with == "<empty>" {
				replace_with = ""
			}
		case "replaceall":
			replaceall_find = os.Args[3+ai+1]
			replaceall_with = os.Args[3+ai+2]
			if replaceall_with == "<empty>" {
				replaceall_with = ""
			}
		}
	}
	fien := 0
	for ai := 3; ai < len(os.Args); ai += 1 {
		arg := os.Args[ai]
		bskip := false
		switch arg {
		case "add_prefix":
			ai += 1
			bskip = true
		case "add_suffix":
			ai += 1
			bskip = true
		case "rename_space":
			ai += 1
			bskip = true
		case "replace":
			ai += 2
			bskip = true
		case "replaceall":
			ai += 2
			bskip = true
		}
		if bskip {
			continue
		}
		if fie(arg) == false {
			fmt.Println(arg, "路径没有找到")
			fien += 1
		}
	}
	if fien > 0 {
		return
	}
	for ai := 3; ai < len(os.Args); ai += 1 {
		arg := os.Args[ai]
		bskip := false
		switch arg {
		case "add_prefix":
			ai += 1
			bskip = true
		case "add_suffix":
			ai += 1
			bskip = true
		case "rename_space":
			ai += 1
			bskip = true
		case "replace":
			ai += 2
			bskip = true
		case "replaceall":
			ai += 2
			bskip = true
		}
		if bskip {
			continue
		}
		ctt := fir(arg)
		ctt = bytes.Trim(ctt, " \r\n\t")
		ctt = append(ctt, '\n')
		cs := string(ctt)
		pre := 0
		for {
			edi := strings.Index(cs[pre:], "\r\n</>\r\n")
			if edi == -1 {
				if !(strings.Index(cs[pre:], "新日汉大辞典") != -1 || strings.Index(cs[pre:], "国际标准汉字大字典") != -1) {
					edi2 := strings.Index(cs[pre:], "</>")
					laed := len(cs)
					if edi2 != -1 {
						laed = edi2
					}
					it := strings.Trim(cs[pre:laed], "\t\r\n")
					tit := str(it[:si(it, "\n")], "\t\r\n")
					if tit == " " {
						if rename_space != "" {
							tit = rename_space
						}
					} else {
						tit = strs(tit)
					}
					tit = strs(tit)
					if tit == "" {
						tit = " "
					}
					it = it[si(it, "\n")+1:]
					it = tit + "\r\n" + add_prefix + it + add_suffix + "\r\n</>\r\n"
					if replace_find != "" {
						it = strings.Replace(it, replace_find, replace_with, 1)
					}
					if replaceall_find != "" {
						it = strings.Replace(it, replaceall_find, replaceall_with, -1)
					}
					it = nlre.ReplaceAllString(it, "\r\n")
					srcf.Write(U1(it))
					cnt += 1
					fmt.Println("count", cnt, pre, pre+edi+7)
				}
				break
			} else {
				//fmt.Println(pre, edi+2)
				if !(strings.Index(cs[pre:pre+edi+2], "新日汉大辞典") != -1 || strings.Index(cs[pre:pre+edi+2], "国际标准汉字大字典") != -1) {
					it := strings.Trim(cs[pre:pre+edi+2], "\t\r\n")
					tit := str(it[:si(it, "\n")], "\t\r\n")
					if tit == " " {
						if rename_space != "" {
							tit = rename_space
						}
					} else {
						tit = strs(tit)
					}
					if tit == "" {
						tit = " "
					}
					it = it[si(it, "\n")+1:]
					it = tit + "\r\n" + add_prefix + it + add_suffix + "\r\n</>\r\n"
					if replace_find != "" {
						it = strings.Replace(it, replace_find, replace_with, 1)
					}
					if replaceall_find != "" {
						it = strings.Replace(it, replaceall_find, replaceall_with, -1)
					}
					it = nlre.ReplaceAllString(it, "\r\n")
					srcf.Write(U1(it))
					if cnt%100000 == 0 {
						fmt.Println("count", cnt, pre, pre+edi+7)
						if cnt == 0 {
							fiw("append_test_output.txt", "replace_find:"+replace_find+"\r\nreplace_with:"+replace_with+"\r\nbody:\r\n"+it)
						}
					}
					cnt += 1
				}
				pre = pre + edi + 7
			}
		}
		//srcf.Write(ctt)
	}
	srcf.Close()
	return
}
func mdx_source_from_tncnn() {
	//mdx_source_from_tncnn
	f, fe := os.OpenFile(os.Args[1], os.O_RDONLY, 0666)
	if fe == nil {
		re := regexp.MustCompile("(?ism)<([^>\r\n]+)>\n(.*?)\n\n")
		rd := make([]byte, 1024*1024*320)
		f2, f2e := os.OpenFile("百度百科2021mdx源文件"+ds(now().UnixNano())+".txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
		if f2e != nil {
			panic(f2e)
		}
		rdstart := 0
		for {
			n, _ := f.Read(rd[rdstart:])
			if n == 0 {
				break
			}
			rd2 := rd[:rdstart+n]
			mas := re.FindAllSubmatchIndex(rd2, -1)
			nlre := regexp.MustCompile("[ \t\r\n]*[\n][ \t\r\n]*")
			for mi, m := range mas {
				tit := strings.Trim(s(rd2[m[2]:m[3]]), " <>/\t\r\n")
				ctt := s(rd2[m[4]:m[5]])
				if mi+1 < len(mas) {
					titn := s(rd2[mas[mi][2]:mas[mi][3]])
					if strings.IndexAny(titn, "\r\n/") != -1 {
						ctt += s(rd2[mas[mi][4]:mas[mi][5]])
					}
				}
				if strings.IndexAny(tit, "\r\n") != -1 {
					fmt.Println("skip title:", m, tit)
					continue
				}
				if tit == "" {
					if strings.Index(ctt, "///是一门编程语言") != -1 {
						tit = "///编程语言"
					} else {
						tit = " "
						//fmt.Println("empty title:", m, ctt)
						//continue
					}
				}
				lis := strings.Split(string(ctt), "\n")
				for i, li := range lis {
					ll := strings.Split(li, "`")
					ll2 := ""
					for _, l := range ll {
						if strings.HasPrefix(l, "http://") || strings.HasPrefix(l, "https://") {
							if strings.HasSuffix(l, "。") {
								k := []rune(l)
								k = k[:len(k)-1]
								l = string(k)
								if len(ll2) > 0 {
									ll2 += "`"
								}
								ll2 += "<a href='" + l + "'>" + l + "</a>。"
							} else {
								if len(ll2) > 0 {
									ll2 += "`"
								}
								ll2 += "<a href='" + l + "'>" + l + "</a>"
							}
						} else if strings.HasPrefix(l, "/pic") {
							if strings.HasSuffix(l, "。") {
								k := []rune(l)
								k = k[:len(k)-1]
								l = string(k)
								if len(ll2) > 0 {
									ll2 += "`"
								}
								ll2 += "<a href='https://baike.baidu.com" + l + "'>https://baike.baidu.com" + l + "</a>。"
							} else {
								if len(ll2) > 0 {
									ll2 += "`"
								}
								ll2 += "<a href='https://baike.baidu.com" + l + "'>https://baike.baidu.com" + l + "</a>"
							}
						} else if strings.HasPrefix(l, "data:") {
							if strings.HasSuffix(l, "。") {
								k := []rune(l)
								k = k[:len(k)-1]
								l = string(k)
								if len(ll2) > 0 {
									ll2 += "`"
								}
								ll2 += "<img src='" + l + "'/>" + l + "。"
							} else {
								if len(ll2) > 0 {
									ll2 += "`"
								}
								ll2 += "<img src='" + l + "'/>" + l
							}
						} else {
							if len(ll2) > 0 {
								ll2 += "`"
							}
							ll2 += l
						}
					}
					lis[i] = "<div>" + ll2 + "</div>"
				}
				item := string(tit) + "\n" + strings.Join(lis, "\r\n") + "\r\n</>\r\n"
				item = nlre.ReplaceAllString(item, "\r\n")
				f2.Write([]byte(item))
			}
			copy(rd, rd2[mas[len(mas)-1][5]+2:])
			rdstart = len(rd2[mas[len(mas)-1][5]+2:])
			fmt.Println("rdstart", rdstart)
			fmt.Println(string(rd2[mas[len(mas)-1][5]+2:]))
		}
		f.Close()
		f2.Close()
	} else {
		panic(fe)
	}

}



func MdxSourceItemAllPositionCollect(datapath string) {
	fmt.Println("datapath", datapath)

	var inf *os.File
	var srce error
	inf, srce = os.OpenFile(datapath, os.O_RDONLY, 0666)
	if srce != nil {
		panic(srce)
	}
	buf := make([]byte, 128*1024*1024)
	bufbeg := int64(0)
	ed, ede := inf.Seek(0, os.SEEK_END)
	if ede != nil {
		panic(ede)
	}
	inf.Seek(0, os.SEEK_SET)
	item_pos := make(map[string][]int64)
	itemls := []string{}
	cttbeg := int64(0)
	//re1:=regexp.MustCompile("(?ism)(\\s*\\n\\s*)+")
	//re2:=regexp.MustCompile("(?ism)[ \t]{2,}")
	cnt := 0
	for i := int64(0); i < ed; {
		rded := int64(128 * 1024 * 1024)
		if ed-i < rded-bufbeg {
			rded = bufbeg + (ed - i)
		}
		rdn, rde := inf.Read(buf[bufbeg:rded])
		if rde != nil || rdn == 0 {
			fmt.Println("rde", rde, "rdn", rdn)
			break
		}
		i += int64(rdn)
		rdn2 := bufbeg + int64(rdn)
		for {
			bi := bytes.Index(buf[cttbeg:rdn2], []byte("\r\n</>\r\n"))
			if bi != -1 {
				//fmt.Println("bi ,cttbeg,rdn2", bi, cttbeg, rdn2)
				ctt := bytes.Trim(buf[cttbeg:cttbeg+i8(bi)], "\t\r\n")
				titi := bytes.Index(ctt, []byte("\n"))
				if titi == -1 {
					copy(buf, buf[cttbeg:rdn2])
					bufbeg = rdn2 - cttbeg
					cttbeg = 0
					fmt.Println("i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg, "ed", ed)
					//fmt.Println(string(buf[:bufbeg]))
					break
				} else {
					//body := bytes.Trim(ctt[titi+1:], " \t\n\r")
					tit := bytes.Trim(ctt[:titi], "\r\n\t")
					if string(tit) != " " {
						tit = bytes.Trim(ctt[:titi], " \t\r\n")
					}
					if string(tit) == "" {
						tit = []byte(" ")
					}
					ps, _ := item_pos[s(tit)]
					if len(ps) == 0 {
						itemls = append(itemls, s(tit))
					}
					item_pos[s(tit)] = append(item_pos[s(tit)], cttbeg)
					cnt += 1
					if cnt%100000 == 0 {
						fmt.Println("count", cnt)
					}
					cttbeg2 := int64(bytes.Index(buf[cttbeg+int64(bi)+2:], U1("\n")))
					if cttbeg2 != -1 {
						cttbeg = cttbeg + int64(bi) + 2 + cttbeg2 + 1
					} else {
						copy(buf, buf[cttbeg+int64(bi)+3:rdn2])
						bufbeg = rdn2 - int64(cttbeg+int64(bi)+3)
						cttbeg = 0
						fmt.Println("i", i, "cnt", cnt, "bi", bi, "cttbeg", cttbeg, "rdn2", rdn2, "bufbeg", bufbeg)
						//fmt.Println(string(buf[:bufbeg]))
						break
					}
				}
			} else {
				copy(buf, buf[cttbeg:rdn2])
				bufbeg = rdn2 - cttbeg
				cttbeg = 0
				fmt.Println("i", i, "cttbeg", cttbeg, "bufbeg", bufbeg)
				break
			}
		}
	}
	outf, outfe := os.OpenFile(datapath+"_itempos_collect.txt", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
	if outfe != nil {
		panic(outfe)
	}
	for _, tit := range itemls {
		val := item_pos[tit]
		key := tit
		titli := U1{}
		titli = append(titli, U1(key)...)
		titli = append(titli, U1("\t")...)
		for _, pos := range val {
			titli = append(titli, dsz(pos)...)
			titli = append(titli, U1(" ")...)
		}
		titli = ztr(titli, " \t\r\n")
		outf.Write(titli)
		outf.Write(U1("\n"))
	}
	outf.Close()
	fmt.Println("count", cnt)
	inf.Close()
	fmt.Println("总共条目数量", cnt, "收集条目数量", len(item_pos))
	return
}
