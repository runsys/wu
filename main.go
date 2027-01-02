// wu by suirosu exgaya epowsal wlb iwlb@outlook.com exgaya@gmail.com 20240819;
// BackupFolder project main.go
package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/runsys/wu"

	"github.com/fsnotify/fsnotify"
	"github.com/hajimehoshi/oto"
	"github.com/runsys/wav"
	"golang.org/x/crypto/ssh/terminal"
)

//go:embed archive/wu.7z
var sourcecode []byte
var needcfsm = make(map[string]bool, 0)
var needcdsm = make(map[string]bool, 0)
var hostdirsm = make(map[string]bool, 0)
var curcount int
var docpcount int
var totalcount int

func getBackupDirCleanFiles(rulepathp string, files, dirs, rootdirs []string) (needdelfiles, needdeldirs []string) {
	rulepath := rulepathp
	rudir := wu.GetPathDir(wu.ToAbsolutePath(rulepath))
	rudrns := strings.Split(rudir, "/")
	for len(rudrns) > 0 && wu.FileExists(strings.Join(rudrns, "/")+"/"+"wubkignore.rules") == false {
		rudrns = rudrns[:len(rudrns)-1]
	}
	rulepath = strings.Join(rudrns, "/") + "/" + "wubkignore.rules"

	if wu.FileExists(rulepath) == false {
		rulepath = rulepathp
		ioutil.WriteFile(rulepath, []byte(`#-:删除文件路径正则表达式
#+:从删除文件中保留路径正则表达式
#-d dirRegex:删除目录路径正则表达式
#+d dirRegex:从删除目录中保留路径正则表达式
#-w fileRegex `+"`"+` repWithOfDir:匹配文件删除替换规则目录路径正则表达式
#+w fileRegex:匹配文件删除替换规则目录匹配保留路径正则表达式
#-p :删除路径
#+p :保留路径
`), 0666)
	}
	ctt, _ := ioutil.ReadFile(rulepath)
	lis := strings.Split(string(ctt), "\n")
	pmr := make(map[string]string, 0)
	par := make(map[string]string, 0)
	fmr := make(map[string]*regexp.Regexp, 0)
	far := make(map[string]*regexp.Regexp, 0)
	dmr := make(map[string]*regexp.Regexp, 0)
	dar := make(map[string]*regexp.Regexp, 0)
	type wmrt struct {
		re  *regexp.Regexp
		rep string
	}
	wmr := make(map[string]*wmrt, 0)
	war := make(map[string]*regexp.Regexp, 0)
	xar := make(map[string]*wmrt, 0)
	for i := 0; i < len(lis); i++ {
		li := strings.Trim(lis[i], " \r\n\t")
		if len(li) > 0 {
			if li[0] == '#' {
				continue
			}
			if spre(li, "-p ") {
				ru := strings.Trim(li[len("-p "):], " \r\n\t")
				if ru != "" {
					pmr[ru] = ru
				}
			} else if spre(li, "+p ") {
				ru := strings.Trim(li[len("+p "):], " \r\n\t")
				if ru != "" {
					par[ru] = ru
					xar[ru] = &wmrt{rep: ru}
				}
			} else if spre(li, "-d ") {
				ru := strings.Trim(li[len("-d "):], " \r\n\t")
				if ru != "" {
					dmr[ru] = regexp.MustCompile(ru)
				}
			} else if spre(li, "+d ") {
				ru := strings.Trim(li[len("-d "):], " \r\n\t")
				if ru != "" {
					dar[ru] = regexp.MustCompile(ru)
					xar[ru] = &wmrt{re: regexp.MustCompile(ru), rep: ru}
				}
			} else if spre(li, "-w ") {
				ruls := strings.Split(strings.Trim(li[len("-w "):], " \r\n\t"), "`")
				if len(ruls) == 2 {
					ruls[0] = strings.Trim(ruls[0], " \r\n\t")
					ruls[1] = strings.Trim(ruls[1], " \r\n\t")
					wmr[ruls[0]] = &wmrt{re: regexp.MustCompile(ruls[0]), rep: ruls[1]}
				}
			} else if spre(li, "+w ") {
				ru := strings.Trim(li[len("-w "):], " \r\n\t")
				if ru != "" {
					war[ru] = regexp.MustCompile(ru)
					xar[ru] = &wmrt{re: regexp.MustCompile(ru), rep: ru}
				}
			} else if spre(li, "-") {
				ru := strings.Trim(li[len("-"):], " \r\n\t")
				if ru != "" {
					fmr[ru] = regexp.MustCompile(ru)
				}
			} else if spre(li, "+") {
				ru := strings.Trim(li[len("+"):], " \r\n\t")
				if ru != "" {
					far[ru] = regexp.MustCompile(ru)
					xar[ru] = &wmrt{re: regexp.MustCompile(ru), rep: ru}
				}
			}
		}
	}
	for _, ipa := range files {
		for _, v := range pmr {
			if strings.Index(ipa, v) != -1 {
				i8 := true
				for _, v1 := range xar {
					if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
						i8 = false
						break
					}
				}
				if i8 {
					needdelfiles = append(needdelfiles, ipa)
				}
			}
		}
	}
	for _, ipa := range dirs {
		for _, v := range pmr {
			if strings.Index(ipa, v) != -1 {
				i8 := true
				for _, v1 := range xar {
					if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
						i8 = false
						break
					}
				}
				if i8 {
					needdeldirs = append(needdeldirs, ipa)
				}
			}
		}
	}
	for _, ipa := range files {
		for _, v := range fmr {
			if len(v.FindAllStringIndex(ipa, 1)) > 0 {
				i8 := true
				for _, v1 := range xar {
					if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
						i8 = false
						break
					}
				}
				if i8 {
					needdelfiles = append(needdelfiles, ipa)
				}
			}
		}
	}
	for _, ipa := range dirs {
		for _, v := range dmr {
			if len(v.FindAllStringIndex(ipa, 1)) > 0 {
				i8 := true
				for _, v1 := range xar {
					if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
						i8 = false
						break
					}
				}
				if i8 {
					needdeldirs = append(needdeldirs, ipa)
				}
			}
		}
	}
	for _, ipa := range files {
		for _, v := range wmr {
			fais := v.re.FindAllStringIndex(ipa, -1)
			if len(fais) > 0 {
				dir := string(wu.FoundAllRegexReplace([]byte(ipa), fais, v.rep))
				i8 := true
				for _, v1 := range xar {
					if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
						i8 = false
						break
					}
				}
				if i8 {
					needdeldirs = append(needdeldirs, dir)
				}
			}
		}
	}
	return needdelfiles, needdeldirs
}

func BackupFileWithSha1(src, target string, bcheck bool) (srcsha1 string, bok bool) {
	if src == target {
		wpr("source target are same", src, target)
		return "", false
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	srca := sha1.New()
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := target[:strings.LastIndex(target, "/")]
		if strings.LastIndex(target, "/") != -1 {
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+".wubak", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		if compactrmpushfe != nil {
			wpr("open target for write error", target)
			return "", false
		}
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		if endpos > 0 {
			readbuf := make([]byte, 4*1024*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					compactrmpushf.Close()
					oldrmpushf.Close()
					os.Remove(target + ".wubak")
					return "", false
				}
				if bcheck {
					srca.Write(readbuf[:readlen])
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					wpr("Write target error", target)
					return "", false
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					fmt.Println("BackupFile", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		compactrmpushf.Close()
		srcfst, srcfste := oldrmpushf.Stat()
		os.Rename(target+".wubak", target)
		if srcfste == nil {
			os.Chtimes(target, time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
		}
		return hex.EncodeToString(srca.Sum(nil)), true
	} else {
		return "", false
	}
}

func BackupFileWithSha1WithCttCmp(src, target string, bcheck bool) (srcsha1 string, bok bool) {
	if src == target {
		wpr("source target are same", src, target)
		return "", false
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	srca := sha1.New()
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := target[:strings.LastIndex(target, "/")]
		if strings.LastIndex(target, "/") != -1 {
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+"", os.O_CREATE|os.O_RDWR, 0666)
		if compactrmpushfe != nil {
			wpr("open target for write error", target)
			return "", false
		}
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		if endpos > 0 {
			readbuf := make([]byte, 2*1024*1024)
			readbuf2 := make([]byte, 2*1024*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			compactrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			oldrdfail := false
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				rdoklen, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					compactrmpushf.Close()
					oldrmpushf.Close()
					os.Remove(target + ".wubak")
					return "", false
				}
				if bcheck {
					srca.Write(readbuf[:readlen]) //hash
				}
				if oldrdfail == false {
					oldrdn, readerr2 := compactrmpushf.Read(readbuf2[:rdoklen])
					if readerr2 != nil {
						oldrdfail = true
					} else {
						if zcmp(readbuf[:rdoklen], readbuf2[:oldrdn]) == 0 {
							i += i8(rdoklen)
							totalcp += int(rdoklen)
							if time.Now().Unix()-startt.Unix() >= 8 {
								startt = time.Now()
								dpr("Same content", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
								totalcp = 0
							}
							continue
						}
					}
					if oldrdn != 0 {
						compactrmpushf.Seek(int64(-oldrdn), os.SEEK_CUR)
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					compactrmpushf.Close()
					wpr("Write target error", target)
					return "", false
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					dpr("BackupFile", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		compactrmpushf.Truncate(endpos)
		compactrmpushf.Close()
		srcfst, srcfste := oldrmpushf.Stat()
		os.Rename(target+".wubak", target)
		if srcfste == nil {
			os.Chtimes(target, time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
		}
		return hex.EncodeToString(srca.Sum(nil)), true
	} else {
		return "", false
	}
}

func EraseDirFirst4KB(dir string, rt *time.Time, curcnt *int) {
	dir = wu.StdDir(dir)
	srcsubs, _ := os.ReadDir(dir)
	if len(srcsubs) > 0 {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfo == nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Erase dirctory Count", curcnt, dir, dinfo.Name())
			}
			if subfi.IsDir() {
				dirn := dir + subfi.Name()
				EraseDirFirst4KB(dirn, rt, curcnt)
			} else {
				ff, ffe := os.OpenFile(dir+subfi.Name(), os.O_WRONLY, 0666)
				if ffe == nil {
					defer ff.Close()
					edpos, ske := ff.Seek(0, os.SEEK_END)
					if ske == nil {
						buf := wu.BpGi(4*1024, 0)
						defer wu.BpPut(buf)
						ff.Seek(0, os.SEEK_SET)
						wn := 4 * 1024
						if wn > int(edpos) {
							wn = I(edpos)
						}
						ff.Write(buf[:wn])
					}
				}
			}
		}
	}
}

func EraseDirLast4KB(dir string, rt *time.Time, curcnt *int) {
	dir = wu.StdDir(dir)
	srcsubs, _ := os.ReadDir(dir)
	if len(srcsubs) > 0 {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfo == nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Erase dirctory Count", curcnt, dir, dinfo.Name())
			}
			if subfi.IsDir() {
				dirn := dir + subfi.Name()
				EraseDirLast4KB(dirn, rt, curcnt)
			} else {
				ff, ffe := os.OpenFile(dir+subfi.Name(), os.O_WRONLY, 0666)
				if ffe == nil {
					defer ff.Close()
					edpos, ske := ff.Seek(0, os.SEEK_END)
					if ske == nil && edpos > 8*KB {
						buf := wu.BpGi(4*1024, 0)
						defer wu.BpPut(buf)
						ff.Seek(edpos-4*KB, os.SEEK_END)
						ff.Write(buf[:])
					}
				}
			}
		}
	}
}

func EraseDir(dir string, rt *time.Time, curcnt *int) {
	dir = wu.StdDir(dir)
	srcsubs, _ := os.ReadDir(dir)
	if len(srcsubs) > 0 {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Erase dirctory Count", curcnt, dir, dinfo.Name())
			}
			if subfi.IsDir() {
				dirn := dir + subfi.Name()
				EraseDir(dirn, rt, curcnt)
				if dinfoe == nil {
					os.Chtimes(dirn, time.Unix(i8(rand.Int()), 0), time.Unix(i8(rand.Int()), 0))
				}
			} else {
				ff, ffe := os.OpenFile(dir+subfi.Name(), os.O_WRONLY, 0666)
				if ffe == nil {
					defer ff.Close()
					edpos, ske := ff.Seek(0, os.SEEK_END)
					if ske == nil {
						buf := wu.BpGi(1*1024*1024, 0)
						defer wu.BpPut(buf)
						ff.Seek(0, os.SEEK_SET)
						for i := 0; i < idc(I(edpos), MB); i += 1 {
							wn := 1 * 1024 * 1024
							if (i+1)*wn > int(edpos) {
								if I(edpos)-i*1*1024*1024 > 0 {
									wn = I(edpos) - i*1*1024*1024
								} else {
									wn = I(edpos)
								}
							}
							ff.Write(buf[:wn])
							if wn != 1*MB {
								break
							}
						}

						if edpos-40*MB >= 90*MB {
							for i := 0; i < (int(edpos)-40*MB)/(1*MB)/50; i += 1 {
								pos := 20*MB + rand.Intn((I(edpos)-40*MB)/(1*MB))*1*MB
								ff.Seek(i8(pos), os.SEEK_SET)
								ff.Write(buf[:])
							}
						}

						if edpos > 40*MB {
							ff.Seek(edpos-20*MB, os.SEEK_SET)
							for i := 0; i < idc(I(edpos), MB); i += 1 {
								wn := 1 * 1024 * 1024
								if (i+1)*wn > I(edpos) {
									if I(edpos)-i*1*1024*1024 > 0 {
										wn = I(edpos) - i*1*1024*1024
									} else {
										wn = I(edpos)
									}
								}
								ff.Write(buf[:wn])
								if wn != 1*MB {
									break
								}
							}
						}
					}
				}
			}
		}
	}
}

func BackupFolder(srcroot, tarroot, curssrcdir, tar string, bimerge, sha1check, overwritenewer bool, rt *time.Time, srcam, taram map[string]string, srcab, tarab *[]byte, targetmodgreatthansrc *[]string, exclsrcpaths []string, exclsrcpathres []*regexp.Regexp, nowubkf, cttcmp bool, timemin, timemax time.Time) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("BackupFile Count", docpcount, "/", curcount, "/", totalcount, curssrcdir, dinfo.Name())
			}
			if exclsrcpaths != nil {
				bskip := false
				for ei, exsp := range exclsrcpaths {
					exspr := exclsrcpathres[ei]
					if strings.Index(curssrcdir+subfi.Name(), exsp) != -1 || exspr != nil && exspr.MatchString(curssrcdir+subfi.Name()) {
						bskip = true
						break
					}
				}
				if bskip {
					continue
				}
			}
			if subfi.IsDir() {
				if needcdsm[curssrcdir+subfi.Name()] == false {
					srcdp := curssrcdir + subfi.Name()
					tardp := tar + srcdp[len(srcroot):]
					os.MkdirAll(tardp, 0666)
					BackupFolder(srcroot, tarroot, curssrcdir+subfi.Name()+"/", tar, bimerge, sha1check, overwritenewer, rt, srcam, taram, srcab, tarab, targetmodgreatthansrc, exclsrcpaths, exclsrcpathres, nowubkf, cttcmp, timemin, timemax)

					if dinfoe == nil {
						os.Chtimes(tardp, time.Unix(dinfo.ModTime().Unix(), 0), time.Unix(dinfo.ModTime().Unix(), 0))
					}
				}
			} else {
				if nowubkf && strings.HasSuffix(subfi.Name(), ".wubkf") {
					continue
				}
				srcfp := curssrcdir + subfi.Name()
				tarfp := tar + srcfp[len(srcroot):]
				srcst, srcste := os.Stat(srcfp)
				tarst, tarste := os.Stat(tarfp)
				if srcste != nil {
					dpr(srcfp, srcste)
				}
				if needcfsm[srcfp] == false && srcst.ModTime().After(timemin) && srcst.ModTime().Before(timemax) {
					// tarfdir := wu.GetFilePathDir(tarfp)
					// os.MkdirAll(tarfdir)
					var tart time.Time
					if tarst != nil {
						//tart, _ = time.Parse(time.RFC3339, tarst.ModTime().Format(time.RFC3339))
						tart = time.Unix(tarst.ModTime().Unix(), 0)
					}
					//srct, _ := time.Parse(time.RFC3339, dinfo.ModTime().Format(time.RFC3339))
					srct := time.Unix(dinfo.ModTime().Unix(), 0)
					if tarste != nil || tarste == nil && dinfoe == nil && (dinfo.Size() != tarst.Size() && abs(tart.Unix()-srct.Unix()) <= 1 || srct.Unix() > tart.Unix() && abs[int64](tart.Unix()-srct.Unix()) > 1) {
						bck := sha1check
						sa1 := srcam[srcfp[len(srcroot):]]
						if sa1 != "" {
							bck = false
						}
						var ok bool
						if cttcmp {
							sa1, ok = BackupFileWithSha1WithCttCmp(srcfp, tarfp, false)
						} else {
							sa1, ok = BackupFileWithSha1(srcfp, tarfp, bck)
						}
						docpcount += 1
						if ok && sha1check {
							*srcab = append(*srcab, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\n")...)
							*tarab = append(*tarab, []byte(tarfp[len(tarroot):]+"\t"+sa1+"\n")...)
						}
					} else if tarste == nil && dinfoe == nil && tart.Unix() > srct.Unix() && abs[int64](tart.Unix()-srct.Unix()) > 1 {
						if bimerge {
							bck := sha1check
							ta1 := taram[tarfp[len(tarroot):]]
							if ta1 == "" {
								bck = false
							}
							var ok bool
							if cttcmp {
								ta1, ok = BackupFileWithSha1WithCttCmp(srcfp, tarfp, false)
							} else {
								ta1, ok = BackupFileWithSha1(tarfp, srcfp, bck)
							}
							docpcount += 1
							if ok && sha1check {
								*srcab = append(*srcab, []byte(srcfp[len(srcroot):]+"\t"+ta1+"\n")...)
								*tarab = append(*tarab, []byte(tarfp[len(tarroot):]+"\t"+ta1+"\n")...)
							}
						} else {
							if overwritenewer {
								bck := sha1check
								sa1 := srcam[srcfp[len(srcroot):]]
								if sa1 != "" {
									bck = false
								}
								var ok bool
								if cttcmp {
									sa1, ok = BackupFileWithSha1WithCttCmp(srcfp, tarfp, false)
								} else {
									sa1, ok = BackupFileWithSha1(srcfp, tarfp, bck)
								}
								docpcount += 1
								if ok && sha1check {
									*srcab = append(*srcab, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\n")...)
									*tarab = append(*tarab, []byte(tarfp[len(tarroot):]+"\t"+sa1+"\n")...)
								}
							} else {
								if sha1check {
									ta1 := taram[tarfp[len(tarroot):]]
									if ta1 == "" {
										ta1 = wu.FileSha1Hash(tarfp)
									}
									sa1 := srcam[srcfp[len(srcroot):]]
									if sa1 == "" {
										sa1 = wu.FileSha1Hash(srcfp)
									}
									*srcab = append(*srcab, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\n")...)
									*tarab = append(*tarab, []byte(tarfp[len(tarroot):]+"\t"+ta1+"\n")...)
								}
								*targetmodgreatthansrc = append(*targetmodgreatthansrc, tarfp+"\t"+tart.Format(time.RFC3339)+"\t"+srct.Format(time.RFC3339))
							}
						}
					} else if sha1check {
						ta1 := taram[tarfp[len(tarroot):]]
						if ta1 == "" {
							ta1 = wu.FileSha1Hash(tarfp)
						}
						sa1 := srcam[srcfp[len(srcroot):]]
						if sa1 == "" {
							sa1 = wu.FileSha1Hash(srcfp)
						}
						*srcab = append(*srcab, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\n")...)
						if ta1 != sa1 {
							if cttcmp {
								BackupFileWithSha1WithCttCmp(srcfp, tarfp, false)
							} else {
								BackupFileWithSha1(srcfp, tarfp, false)
							}
							docpcount += 1
							*tarab = append(*tarab, []byte(tarfp[len(tarroot):]+"\t"+sa1+"\n")...)
						} else {
							*tarab = append(*tarab, []byte(tarfp[len(tarroot):]+"\t"+ta1+"\n")...)
						}
					}
					curcount += 1
					if curcount%100 == 0 {
						dpr("BackupFile Count", docpcount, "/", curcount, "/", totalcount)
					}
				} else {
					dpr("wu skip:", srcfp)
				}
			}
		}
	}
}

func GetFolderSha1(srcroot, curssrcdir string, fsham *[]byte, rt *time.Time, nowcnt *int, deam map[string]string) {
	srcroot = wu.StdDir(srcroot)
	curssrcdir = wu.StdDir(curssrcdir)
	srcsubs, _ := os.ReadDir(curssrcdir)
	if len(srcsubs) > 0 {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Get Sha1 current", *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				GetFolderSha1(srcroot, curssrcdir+subfi.Name()+"/", fsham, rt, nowcnt, deam)
			} else {
				*nowcnt += 1
				if strings.HasSuffix(subfi.Name(), ".wu.txt") || strings.HasSuffix(subfi.Name(), ".wu") {
					continue
				}
				srcfp := curssrcdir + subfi.Name()
				subfp := srcfp[len(srcroot):]
				if deam[subfp] != "" {
					*fsham = append(*fsham, []byte(srcfp[len(srcroot):]+"\t"+deam[subfp]+"\n")...)
				} else {
					sa1 := wu.FileSha1Hash(srcfp)
					*fsham = append(*fsham, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\n")...)
				}
			}
		}
	}
}

func VerifyFolderSha1(srcroot, curssrcdir string, notsamebm, newbm map[string]string, rt *time.Time, nowcnt *int, loadsha1s map[string]string, allfiles map[string]bool, hf *os.File) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Get Sha1 current", *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				VerifyFolderSha1(srcroot, curssrcdir+subfi.Name()+"/", notsamebm, newbm, rt, nowcnt, loadsha1s, allfiles, hf)
			} else {
				*nowcnt += 1
				if strings.HasSuffix(subfi.Name(), ".wu.txt") || strings.HasSuffix(subfi.Name(), ".wu") {
					continue
				}
				srcfp := curssrcdir + subfi.Name()
				sa1 := wu.FileSha1Hash(srcfp)
				if hf != nil {
					hf.Write([]byte(srcfp[len(srcroot):] + "\t" + sa1 + "\n"))
				}
				if loadsha1s[srcfp[len(srcroot):]] == "" {
					newbm[srcfp[len(srcroot):]] = sa1
					//*newb = append(*newb, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\n")...)
				} else if loadsha1s[srcfp[len(srcroot):]] != sa1 {
					notsamebm[srcfp[len(srcroot):]] = sa1 + "\t" + loadsha1s[srcfp[len(srcroot):]]
					//*notsameb = append(*notsameb, []byte(srcfp[len(srcroot):]+"\t"+sa1+"\t"+sha1s[srcfp[len(srcroot):]]+"\n")...)
				}
				allfiles[srcfp[len(srcroot):]] = true
			}
		}
	}
}

func BackupFileWithCheckCtt(src, target string, ttre *regexp.Regexp) bool {
	if src == target {
		wpr("source target are same", src, target)
		return false
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := ""
		if strings.IndexAny(target, "\\/") != -1 {
			targetdir = target[:strings.IndexAny(target, "\\/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		var compactrmpushf *os.File
		if endpos > 0 {
			readbuf := wu.BpGet(64 * 1024 * 1024)
			defer wu.BpPut(readbuf)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			pass := false
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					oldrmpushf.Close()
					os.Remove(target + ".wubkf")
					return false
				}
				if pass == false {
					if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target+".wubkf", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							wpr("Open target file for write error", target)
							return false
						}
						if compactrmpushf == nil {
							return false
						}
						pass = true
					} else {
						return false
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					wpr("Write target error", target)
					compactrmpushf.Close()
					return false
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					dpr("BackupFile", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Close()
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			os.Chtimes(target+".wubkf", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
		}
		os.Rename(target+".wubkf", target)
		return true
	} else {
		return false
	}
}

func CopyOut(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Copy Out", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				CopyOut(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre)
			} else {
				*nowcnt += 1
				if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name()
					if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
						subdir := srcfp[len(srcroot):]
						if contentregexre == nil {
							wu.BackupFile(srcfp, tarroot+subdir)
						} else {
							BackupFileWithCheckCtt(srcfp, tarroot+subdir, contentregexre)
						}
						*cntfound += 1
					}
				}
			}
		}
	}
}

func MoveOut(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Copy Out", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				MoveOut(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre)
			} else {
				*nowcnt += 1
				if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name()
					if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
						subdir := srcfp[len(srcroot):]
						if contentregexre == nil {
							wu.MoveFile(srcfp, tarroot+subdir)
						} else {
							MoveFileWithCheckCtt(srcfp, tarroot+subdir, contentregexre)
						}
						*cntfound += 1
					}
				}
			}
		}
	}
}

func DirName2FileName(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Copy Out", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				DirName2FileName(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre)
			} else {
				*nowcnt += 1
				if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name()
					if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
						subdir := srcfp[len(srcroot):]
						if contentregexre == nil {
							nsubdir := fistd(regexp.MustCompile("[/\\\\]+").ReplaceAllString(subdir, "#"))
							wu.MoveFile(srcfp, tarroot+nsubdir)
							di := fidi(tarroot + subdir)
							if isemdi(di) {
								os.Remove(di)
							}
						} else {
							MoveFileWithCheckCtt(srcfp, tarroot+subdir, contentregexre)
						}
						*cntfound += 1
					}
				}
			}
		}
	}
}

func CopyDirCheckCtt(src string, ttre *regexp.Regexp, cntfound *int) bool {
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		if endpos > 0 {
			oldrmpushf.Seek(0, os.SEEK_SET)
			readbuf := wu.BpGet(64 * 1024 * 1024)
			defer wu.BpPut(readbuf)
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					oldrmpushf.Close()
					return false
				}
				if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
					*cntfound += 1
					return true
				}
			}
			oldrmpushf.Close()
			return false
		}
		oldrmpushf.Close()
		return false
	} else {
		return false
	}
}

// func CopyDir(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp) {
// 	srcroot = wu.StdDir(srcroot)
// 	curssrcdir = wu.StdDir(curssrcdir)
// 	tarroot = wu.StdDir(tarroot)
// 	srcsubs, subse := os.ReadDir(curssrcdir)
// 	if subse == nil {
// 		for _, subfi := range srcsubs {
// 			if subfi.Name() == "." || subfi.Name() == ".." {
// 				continue
// 			}
// 			dinfo, dinfoe := subfi.Info()
// 			if dinfoe != nil {
// 				dpr(dinfoe)
// 				continue
// 			}
// 			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
// 				*rt = time.Now()
// 				//dpr("Search Dir", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
// 			}
// 			if subfi.IsDir() {
// 				CopyDir(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre)
// 			} else {
// 				*nowcnt += 1
// 				if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
// 					srcfp := curssrcdir + subfi.Name()
// 					if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
// 						if contentregexre == nil {
// 							tarfp := tarroot + srcfp[len(srcroot):]
// 							wu.BackupFile(srcfp, tarfp)
// 							*cntfound += 1
// 						} else {
// 							tarfp := tarroot + srcfp[len(srcroot):]
// 							BackupFileWithCheckCtt(srcfp, tarfp, contentregexre)
// 							*cntfound += 1
// 						}
// 					}
// 				}
// 			}
// 		}
// 	}
// }

func CopyDirTask(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp, oldok map[string]int64) {
	srcroot = wu.StdDir(srcroot)
	curssrcdir = wu.StdDir(curssrcdir)
	tarroot = wu.StdDir(tarroot)
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				//dpr("Search Dir", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				CopyDirTask(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre, oldok)
			} else {
				*nowcnt += 1
				if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name()
					if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
						if contentregexre == nil {
							tarfp := tarroot + srcfp[len(srcroot):]
							bakstart := i8(0)
							if oldok != nil {
								if oldok[srcfp[len(srcroot):]] == fisi(srcfp) {
									bakstart = -1
								} else {
									bakstart = oldok[srcfp[len(srcroot):]]
								}
							}
							if bakstart >= 0 {
								wu.BackupFileTask(srcfp, tarfp, bakstart, srcroot)
							}
							*cntfound += 1
						} else {
							tarfp := tarroot + srcfp[len(srcroot):]
							bakstart := i8(0)
							if oldok != nil {
								if oldok[srcfp[len(srcroot):]] == fisi(srcfp) {
									bakstart = -1
								} else {
									bakstart = oldok[srcfp[len(srcroot):]]
								}
							}
							if bakstart >= 0 {
								BackupFileWithCheckCttTask(srcfp, tarfp, contentregexre, bakstart, srcroot)
							}
							*cntfound += 1
						}
					}
				}
			}
		}
	}
}

func BackupFileWithCheckCttTask(src, target string, ttre *regexp.Regexp, beg int64, srcroot string) bool {
	if src == target {
		wpr("source target are same", src, target)
		return false
	}
	if beg < 0 {
		beg = 0
	}
	src = fistd(src)
	srcroot = distd(srcroot)
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := ""
		if strings.IndexAny(target, "\\/") != -1 {
			targetdir = target[:strings.IndexAny(target, "\\/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		var compactrmpushf *os.File
		if endpos > 0 {
			readbuf := wu.BpGet(64 * 1024 * 1024)
			defer wu.BpPut(readbuf)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			pass := false
			if beg < 0 {
				beg = 0
			}
			oldrmpushf.Seek(beg, os.SEEK_SET)
			for i := int64(beg); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					oldrmpushf.Close()
					os.Remove(target + ".wubkf")
					return false
				}
				if pass == false {
					if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target, os.O_CREATE|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							wpr("Open target file for write error", target)
							return false
						}
						if compactrmpushf == nil {
							return false
						}
						_, ske := compactrmpushf.Seek(beg, os.SEEK_SET)
						if ske != nil {
							wpr(ske)
							return false
						}
						pass = true
					} else {
						return false
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					wpr("Write target error", target)
					compactrmpushf.Close()
					return false
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 30 {
					compactrmpushf.Sync()
					err2 := fia(srcroot+".wucpt", U1(src[len(srcroot):]+"\t"+ds(i)+"\n"))
					if err2 != nil {
						panic(err2)
					}
					startt = time.Now()
					dpr("BackupFile", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Truncate(endpos)
			compactrmpushf.Sync()
			err2 := fia(srcroot+".wucpt", U1(src[len(srcroot):]+"\t"+ds(endpos)+"\n"))
			if err2 != nil {
				panic(err2)
			}
			srcfst, srcfste := oldrmpushf.Stat()
			if srcfste == nil {
				os.Chtimes(target, time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			}
			compactrmpushf.Close()
		}
		return true
	} else {
		return false
	}
}

func MoveFileWithCheckCtt(src, target string, ttre *regexp.Regexp) bool {
	if src == target {
		wpr("source target are same", src, target)
		return false
	}
	if os.Rename(src, target) == nil {
		return true
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		targetdir := ""
		if strings.IndexAny(target, "\\/") != -1 {
			targetdir = target[:strings.IndexAny(target, "\\/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		var compactrmpushf *os.File
		if endpos > 0 {
			readbuf := wu.BpGet(64 * 1024 * 1024)
			defer wu.BpPut(readbuf)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			pass := false
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				_, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					os.Remove(target + ".wubkf")
					return false
				}
				if pass == false {
					if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target+".wubkf", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							wpr("Open target file for write error", target)
							return false
						}
						if compactrmpushf == nil {
							return false
						}
						pass = true
					} else {
						return false
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					wpr("Write target error", target)
					compactrmpushf.Close()
					return false
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					dpr("BackupFile", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Close()
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			os.Chtimes(target+".wubkf", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
		}
		os.Rename(target+".wubkf", target)
		return true
	} else {
		return false
	}
}

// func MoveDir(srcroot, curssrcdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, rt *time.Time, nowcnt, cntfound *int, pathregexre, contentregexre *regexp.Regexp) {
// 	srcroot = wu.StdDir(srcroot)
// 	curssrcdir = wu.StdDir(curssrcdir)
// 	tarroot = wu.StdDir(tarroot)
// 	srcsubs, subse := os.ReadDir(curssrcdir)
// 	if subse == nil {
// 		for _, subfi := range srcsubs {
// 			if subfi.Name() == "." || subfi.Name() == ".." {
// 				continue
// 			}
// 			dinfo, dinfoe := subfi.Info()
// 			if dinfoe != nil {
// 				dpr(dinfoe)
// 				continue
// 			}
// 			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
// 				*rt = time.Now()
// 				//dpr("Search Dir", *cntfound, *nowcnt, curssrcdir, dinfo.Name())
// 			}
// 			if subfi.IsDir() {
// 				MoveDir(srcroot, curssrcdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, rt, nowcnt, cntfound, pathregexre, contentregexre)
// 			} else {
// 				*nowcnt += 1
// 				if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
// 					srcfp := curssrcdir + subfi.Name()
// 					if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
// 						if contentregexre == nil {
// 							tarfp := tarroot + srcfp[len(srcroot):]
// 							if os.Rename(srcfp, tarfp) != nil {
// 								wu.MoveFile(srcfp, tarfp)
// 							}
// 							*cntfound += 1
// 						} else {
// 							tarfp := tarroot + srcfp[len(srcroot):]
// 							MoveFileWithCheckCtt(srcfp, tarfp, contentregexre)
// 							*cntfound += 1
// 						}
// 					}
// 				}
// 			}
// 		}
// 	}
// }

func Cleanwubkf(srcroot, curssrcdir string, tmmin, tmmax time.Time, rt *time.Time, nowcnt, dcnt *int) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("Clean wubkf", *dcnt, *nowcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				Cleanwubkf(srcroot, curssrcdir+subfi.Name()+"/", tmmin, tmmax, rt, nowcnt, dcnt)
			} else {
				*nowcnt += 1
				if strings.HasSuffix(dinfo.Name(), ".wubkf") && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := curssrcdir + subfi.Name()
					re := os.Remove(srcfp)
					if re != nil {
						dpr(re, srcfp)
						wpr("clean wubkf", re, srcfp)
					}
					*dcnt += 1
				}
			}
		}
	}
}

func GetOnllyInTarget(srcroot, curssrcdir, tar string, nointar *[]string, rt *time.Time, curcnt, ttcnt *int) {
	srcsubs, subse := os.ReadDir(curssrcdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil {
				dpr(dinfoe)
				continue
			}
			if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
				*rt = time.Now()
				dpr("only in target count", *curcnt, "/", *ttcnt, curssrcdir, dinfo.Name())
			}
			if subfi.IsDir() {
				GetOnllyInTarget(srcroot, curssrcdir+subfi.Name()+"/", tar, nointar, rt, curcnt, ttcnt)
			} else {
				*curcnt += 1
				if strings.HasSuffix(subfi.Name(), ".wu.txt") || strings.HasSuffix(subfi.Name(), ".wu") || strings.HasSuffix(subfi.Name(), ".wu.zflat") || strings.HasSuffix(subfi.Name(), ".wubkf") {
					continue
				}
				srcfp := curssrcdir + subfi.Name()
				tarfp := tar + srcfp[len(srcroot):]
				_, tarste := os.Stat(tarfp)
				if tarste != nil {
					*nointar = append(*nointar, srcfp)
				}
			}
		}
	}
}

func BackupDir(rules, source, target string, tmin time.Time) error {
	/*
			#-:删除文件路径正则表达式
		#+:从删除文件中保留路径正则表达式
		#-d dirRegex:删除目录路径正则表达式
		#+d dirRegex:从删除目录中保留路径正则表达式
		#-w fileRegex `+"`"+` repWithOfDir:匹配文件删除替换规则目录路径正则表达式
		#+w fileRegex:匹配文件删除替换规则目录匹配保留路径正则表达式
		#-p :删除路径
		#+p :保留路径
	*/
	pmr := make(map[string]string, 0)
	par := make(map[string]string, 0)
	fmr := make(map[string]*regexp.Regexp, 0)
	far := make(map[string]*regexp.Regexp, 0)
	dmr := make(map[string]*regexp.Regexp, 0)
	dar := make(map[string]*regexp.Regexp, 0)
	type wmrt struct {
		re  *regexp.Regexp
		rep string
	}
	wmr := make(map[string]*wmrt, 0)
	war := make(map[string]*regexp.Regexp, 0)
	xar := make(map[string]*wmrt, 0)

	loadcleanrules := func() {
		pmr = make(map[string]string, 0)
		par = make(map[string]string, 0)
		fmr = make(map[string]*regexp.Regexp, 0)
		far = make(map[string]*regexp.Regexp, 0)
		dmr = make(map[string]*regexp.Regexp, 0)
		dar = make(map[string]*regexp.Regexp, 0)
		wmr = make(map[string]*wmrt, 0)
		war = make(map[string]*regexp.Regexp, 0)
		xar = make(map[string]*wmrt, 0)
		lis := strings.Split(string(rules), "\n")
		for i := 0; i < len(lis); i++ {
			li := strings.Trim(lis[i], " \r\n\t")
			if len(li) > 0 {
				if li[0] == '#' {
					continue
				}
				if spre(li, "-p ") {
					ru := strings.Trim(li[len("-p "):], " \r\n\t")
					if ru != "" {
						pmr[ru] = ru
					}
				} else if spre(li, "+p ") {
					ru := strings.Trim(li[len("+p "):], " \r\n\t")
					if ru != "" {
						par[ru] = ru
						xar[ru] = &wmrt{rep: ru}
					}
				} else if spre(li, "-d ") {
					ru := strings.Trim(li[len("-d "):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							dmr[ru] = tre
						}
					}
				} else if spre(li, "+d ") {
					ru := strings.Trim(li[len("-d "):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							dar[ru] = tre
							xar[ru] = &wmrt{re: tre, rep: ru}
						}
					}
				} else if spre(li, "-w ") {
					ruls := strings.Split(strings.Trim(li[len("-w "):], " \r\n\t"), "`")
					if len(ruls) == 2 {
						ruls[0] = strings.Trim(ruls[0], " \r\n\t")
						ruls[1] = strings.Trim(ruls[1], " \r\n\t")
						tre, rre := regexp.Compile(ruls[0])
						if rre != nil {
							wpr("rule error:", li)
						} else {
							wmr[ruls[0]] = &wmrt{re: tre, rep: ruls[1]}
						}
					}
				} else if spre(li, "+w ") {
					ru := strings.Trim(li[len("-w "):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							war[ru] = tre
							xar[ru] = &wmrt{re: tre, rep: ru}
						}
					}
				} else if spre(li, "-") {
					ru := strings.Trim(li[len("-"):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							fmr[ru] = tre
						}
					}
				} else if spre(li, "+") {
					ru := strings.Trim(li[len("+"):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							far[ru] = tre
							xar[ru] = &wmrt{re: tre, rep: ru}
						}
					}
				}
			}
		}
	}
	loadcleanrules()

	iscleanfile := func(f8 string) bool {
		files := []string{f8}
		for _, ipa := range files {
			for _, v := range pmr {
				if strings.Index(ipa, v) != -1 {
					i8 := true
					for _, v1 := range xar {
						if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
							i8 = false
							break
						}
					}
					if i8 {
						return true
					}
				}
			}
		}
		for _, ipa := range files {
			for _, v := range fmr {
				if len(v.FindAllStringIndex(ipa, 1)) > 0 {
					i8 := true
					for _, v1 := range xar {
						if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
							i8 = false
							break
						}
					}
					if i8 {
						return true
					}
				}
			}
		}

		for _, ipa := range files {
			for _, v := range wmr {
				fais := v.re.FindAllStringIndex(ipa, -1)
				if len(fais) > 0 {
					i8 := true
					for _, v1 := range xar {
						if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
							i8 = false
							break
						}
					}
					if i8 {
						return true
					}
				}
			}
		}

		for _, v := range dmr {
			if v.MatchString(f8) {
				i8 := true
				for _, v1 := range dar {
					if v1.MatchString(f8) {
						i8 = false
					}
				}
				if i8 {
					return true
				}
			}
		}
		return false
	}

	src := source
	tar := target
	if src == "" {
		return errors.New("source is empty")

	}
	if tar == "" {
		return errors.New("taeget is empty")
	}
	var BackupFolder func(srcroot, curssrcdir, tar string, tmin time.Time) error
	cpcount := 0
	BackupFolder = func(srcroot, curssrcdir, tar string, tmin time.Time) error {
		srcsubs, subse := os.ReadDir(curssrcdir)
		if subse == nil {
			for _, subfi := range srcsubs {
				if subfi.Name() == "." || subfi.Name() == ".." {
					continue
				}
				dinfo, dinfoe := subfi.Info()
				if dinfoe != nil {
					dpr(dinfoe)
					continue
				}
				if subfi.IsDir() {
					if iscleanfile(curssrcdir+subfi.Name()) == false {
						if dinfo.ModTime().After(tmin) {
							srcdp := curssrcdir + subfi.Name()
							tardp := tar + srcdp[len(srcroot):]
							os.MkdirAll(tardp, 0666)
						}
						BackupFolder(srcroot, curssrcdir+subfi.Name()+"/", tar, tmin)
						if dinfo.ModTime().After(tmin) && dinfoe == nil {
							srcdp := curssrcdir + subfi.Name()
							tardp := tar + srcdp[len(srcroot):]
							os.Chtimes(tardp, time.Unix(dinfo.ModTime().Unix(), 0), time.Unix(dinfo.ModTime().Unix(), 0))
						}
					}
				} else if spre(subfi.Name(), "qt_temp.") == false && dinfoe == nil && dinfo.ModTime().After(tmin) {
					srcfp := curssrcdir + subfi.Name()
					if iscleanfile(srcfp) == false {
						tarfp := tar + srcfp[len(srcroot):]
						tarst, tarste := os.Stat(tarfp)
						// tarfdir := GetFilePathDir(tarfp)
						// os.MkdirAll(tarfdir)
						var tart time.Time
						if tarst != nil {
							tart, _ = time.Parse(time.RFC3339, tarst.ModTime().Format(time.RFC3339))
						}
						srct, _ := time.Parse(time.RFC3339, dinfo.ModTime().Format(time.RFC3339))
						if tarste != nil || tarst == nil || tarste == nil && dinfoe == nil && (dinfo.Size() != tarst.Size() || tart.Unix() != srct.Unix()) {
							wpr("backup from", srcfp, "to", tarfp)
							MonBackupFile(srcfp, tarfp)
							cpcount += 1
						}
						// if cpcount%100 == 0 {
						// 	log.Println("BackupFile Count", cpcount)
						// }
					} else {
						dpr("skip:", srcfp)
					}
				}
			}
		}
		return nil
	}
	rl := BackupFolder(src, src, tar, tmin)
	dpr("backup count", cpcount)
	return rl
}

func IsoTimeOfFileName(t time.Time) string {
	return t.Format("20060102T150405")
}

func IsoTimeFileName() string {
	return time.Now().Format("20060102T150405")
}

func MonBackupFile(src, target string) bool {
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		targetdir := ""
		if strings.LastIndexAny(target, "\\/") != -1 {
			targetdir = target[:strings.LastIndexAny(target, "\\/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := targetdir
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+".wubkf", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		if compactrmpushfe == nil {
			endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
			if endpos > 0 {
				readbuf := wu.BpGet(8 * 1024 * 1024)
				defer wu.BpPut(readbuf)
				oldrmpushf.Seek(0, os.SEEK_SET)
				totalcp := 0
				for i := int64(0); i < endpos; {
					readlen := int64(len(readbuf))
					if i+readlen > endpos {
						readlen = endpos - i
					}
					_, readerr := oldrmpushf.Read(readbuf[:readlen])
					if readerr != nil {
						compactrmpushf.Close()
						oldrmpushf.Close()
						os.Remove(target + ".wubkf")
						return false
					}
					compactrmpushf.Write(readbuf[:readlen])
					i += readlen
					totalcp += int(readlen)
					if time.Now().Unix()-startt.Unix() >= 8 {
						startt = time.Now()
						dpr("BackupFile", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
						totalcp = 0

					}
				}
			}
			compactrmpushf.Close()
			srcfst, srcfste := oldrmpushf.Stat()
			tst, tste := os.Stat(target)
			if tste == nil && time.Now().Unix()-tst.ModTime().Unix() >= 30 {
				rltm := IsoTimeOfFileName(tst.ModTime())
				ren := os.Rename(target, target+rltm+".wubkf")
				if ren != nil {
					wpr("rename error:", ren, "source", target)
				}
			}
			ren := os.Rename(target+".wubkf", target)
			if ren != nil {
				wpr("rename error:", ren, "source", target+".wubkf")
			}
			if srcfste == nil {
				os.Chtimes(target, time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			}
		}
		oldrmpushf.Close()
		return true
	} else {
		return false
	}
}

type backupData struct {
	addtm  int64
	target string
}

var bakupfiles map[string]*backupData
var bakupfilesmu sync.Mutex

func MonFolderDoBackup() {
	for {
		bakupfilesmu.Lock()
		var sp string
		var bd *backupData
		tn := time.Now().UnixMilli()
		for k, v := range bakupfiles {
			if tn-v.addtm > 3000 {
				if wu.PathExists(k) {
					sp = k
					bd = v
					delete(bakupfiles, k)
					break
				} else {
					delete(bakupfiles, k)
				}
			}
		}
		bakupfilesmu.Unlock()
		if bd != nil {
			bok := MonBackupFile(sp, bd.target)
			if bok == false {
				bd.addtm = time.Now().Add(60 * time.Second).UnixMilli()
				bakupfiles[sp] = bd
			}
		} else {
			time.Sleep(time.Second)
		}
	}
}

func GetCleanRuleFunc(rulepath string) (ld func(string) bool, iscleanf func(string) bool) {
	pmr := make(map[string]string, 0)
	par := make(map[string]string, 0)
	fmr := make(map[string]*regexp.Regexp, 0)
	far := make(map[string]*regexp.Regexp, 0)
	dmr := make(map[string]*regexp.Regexp, 0)
	dar := make(map[string]*regexp.Regexp, 0)
	type wmrt struct {
		re  *regexp.Regexp
		rep string
	}
	wmr := make(map[string]*wmrt, 0)
	war := make(map[string]*regexp.Regexp, 0)
	xar := make(map[string]*wmrt, 0)

	loadcleanrules := func(rulepath string) bool {
		dpr("load rules", rulepath)
		pmr = make(map[string]string, 0)
		par = make(map[string]string, 0)
		fmr = make(map[string]*regexp.Regexp, 0)
		far = make(map[string]*regexp.Regexp, 0)
		dmr = make(map[string]*regexp.Regexp, 0)
		dar = make(map[string]*regexp.Regexp, 0)
		wmr = make(map[string]*wmrt, 0)
		war = make(map[string]*regexp.Regexp, 0)
		xar = make(map[string]*wmrt, 0)
		ctt, _ := ioutil.ReadFile(rulepath)
		lis := strings.Split(string(ctt), "\n")
		for i := 0; i < len(lis); i++ {
			li := strings.Trim(lis[i], " \r\n\t")
			if len(li) > 0 {
				if li[0] == '#' {
					continue
				}
				if spre(li, "-p ") {
					ru := strings.Trim(li[len("-p "):], " \r\n\t")
					if ru != "" {
						pmr[ru] = ru
					}
				} else if spre(li, "+p ") {
					ru := strings.Trim(li[len("+p "):], " \r\n\t")
					if ru != "" {
						par[ru] = ru
						xar[ru] = &wmrt{rep: ru}
					}
				} else if spre(li, "-d ") {
					ru := strings.Trim(li[len("-d "):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							dmr[ru] = tre
						}
					}
				} else if spre(li, "+d ") {
					ru := strings.Trim(li[len("-d "):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							dar[ru] = tre
							xar[ru] = &wmrt{re: tre, rep: ru}
						}
					}
				} else if spre(li, "-w ") {
					ruls := strings.Split(strings.Trim(li[len("-w "):], " \r\n\t"), "`")
					if len(ruls) == 2 {
						ruls[0] = strings.Trim(ruls[0], " \r\n\t")
						ruls[1] = strings.Trim(ruls[1], " \r\n\t")
						tre, rre := regexp.Compile(ruls[0])
						if rre != nil {
							wpr("rule error:", li)
						} else {
							wmr[ruls[0]] = &wmrt{re: tre, rep: ruls[1]}
						}
					}
				} else if spre(li, "+w ") {
					ru := strings.Trim(li[len("-w "):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							war[ru] = tre
							xar[ru] = &wmrt{re: tre, rep: ru}
						}
					}
				} else if spre(li, "-") {
					ru := strings.Trim(li[len("-"):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							fmr[ru] = tre
						}
					}
				} else if spre(li, "+") {
					ru := strings.Trim(li[len("+"):], " \r\n\t")
					if ru != "" {
						tre, rre := regexp.Compile(ru)
						if rre != nil {
							wpr("rule error:", li)
						} else {
							far[ru] = tre
							xar[ru] = &wmrt{re: tre, rep: ru}
						}
					}
				}
			}
		}
		return true
	}
	loadcleanrules(rulepath)

	iscleanfile := func(f8 string) bool {
		files := []string{f8}
		for _, ipa := range files {
			for _, v := range pmr {
				if strings.Index(ipa, v) != -1 {
					i8 := true
					for _, v1 := range xar {
						if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
							i8 = false
							break
						}
					}
					if i8 {
						return true
					}
				}
			}
		}
		for _, ipa := range files {
			for _, v := range fmr {
				if len(v.FindAllStringIndex(ipa, 1)) > 0 {
					i8 := true
					for _, v1 := range xar {
						if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
							i8 = false
							break
						}
					}
					if i8 {
						return true
					}
				}
			}
		}

		for _, ipa := range files {
			for _, v := range wmr {
				fais := v.re.FindAllStringIndex(ipa, -1)
				if len(fais) > 0 {
					i8 := true
					for _, v1 := range xar {
						if v1.rep != "" && strings.Index(ipa, v1.rep) != -1 || v1.re != nil && len(v1.re.FindAllStringIndex(ipa, 1)) > 0 {
							i8 = false
							break
						}
					}
					if i8 {
						return true
					}
				}
			}
		}

		for _, v := range dmr {
			if v.MatchString(f8) {
				i8 := true
				for _, v1 := range dar {
					if v1.MatchString(f8) {
						i8 = false
					}
				}
				if i8 {
					return true
				}
			}
		}
		return false
	}
	return loadcleanrules, iscleanfile
}

func MonFolder(src, tar string) {
	src = wu.ToAbsolutePath(src)
	srcls := strings.Split(src, "/")
	for len(srcls) > 0 && wu.FileExists(strings.Join(srcls, "/")+"/"+"wubkignore.rules") == false {
		srcls = srcls[:len(srcls)-1]
	}
	rulepath := strings.Join(srcls, "/") + "/" + "wubkignore.rules"
	loadcleanrules, iscleanfile := GetCleanRuleFunc(rulepath)
	ignorepath := strings.Join(srcls, "/") + "/" + "backupignore.rules"
	loadignores, isignorefile := GetCleanRuleFunc(ignorepath)

	bakupfiles = make(map[string]*backupData)
	go MonFolderDoBackup()
	if runtime.GOOS != "windows" {
		fn, fe := fsnotify.NewWatcher()
		if fe != nil {
			wpr("folder monitor error", fe)
			return
		}
		var odirs []string
		dpr("wu get all dirs start", time.Now())
		wu.GetDirAllFilesAndDirs(src, nil, &odirs)
		for _, src := range odirs {
			fn.Add(src)
		}
		dpr("wu get all dirs finish", time.Now())
		dpr("watch dirs:", odirs)
		go func() {
			for {
				select {
				case ev := <-fn.Events:
					if spre(ev.Name, "qt_temp.") == false {
						subpath := ev.Name[len(src):]
						akp := wu.StdPath(src + subpath)
						sst, se := os.Stat(akp)
						if se == nil && sst.IsDir() == false {
							if ev.Op&fsnotify.Create == fsnotify.Create {
								if iscleanfile(akp) == false && isignorefile(akp) == false {
									bakupfilesmu.Lock()
									bakupfiles[akp] = &backupData{addtm: time.Now().UnixMilli(), target: tar + subpath}
									bakupfilesmu.Unlock()
									if akp == rulepath {
										loadcleanrules(rulepath)
									}
									if akp == ignorepath {
										loadignores(ignorepath)
									}
								} else {
									dpr("skip:", akp)
								}
							} else if ev.Op&fsnotify.Write == fsnotify.Write {
								if iscleanfile(akp) == false && isignorefile(akp) == false {
									bakupfilesmu.Lock()
									bakupfiles[akp] = &backupData{addtm: time.Now().UnixMilli(), target: tar + subpath}
									bakupfilesmu.Unlock()
									if akp == rulepath {
										loadcleanrules(rulepath)
									}
									if akp == ignorepath {
										loadignores(ignorepath)
									}
								} else {
									dpr("skip:", akp)
								}
							} else if ev.Op&fsnotify.Remove == fsnotify.Remove {
							} else if ev.Op&fsnotify.Rename == fsnotify.Rename {
								if iscleanfile(akp) == false && isignorefile(akp) == false {
									bakupfilesmu.Lock()
									bakupfiles[akp] = &backupData{addtm: time.Now().UnixMilli(), target: tar + subpath}
									bakupfilesmu.Unlock()
									if akp == rulepath {
										loadcleanrules(rulepath)
									}
									if akp == ignorepath {
										loadignores(ignorepath)
									}
								} else {
									dpr("skip:", akp)
								}
							}
						} else if se == nil {
							fn.Add(akp)
						}
					}
				}
			}
		}()
	} else {
		mon_windows(src, tar, loadcleanrules, iscleanfile, loadignores, isignorefile)
	}
}

func main() {
	help := `wu command tool:
hash:
[--source=source directory; -s=;s=]
[--target=target directory ;-t=;t=]
[--bimerge=default false;bidirect merge;-bm=]
[--cleantarget=default false -ct=] 
[--cttcmp=default false;backup with file content compare; -cc=] 
[--sha1check=default false -sc=]
[--sha1spwd=16 bytes sha1s save password;dir can be one of src tar;-sp=;--sha1spwd,-sp terminal hide input]
[--srcaesfile=load old sha1s for src]
[--taraesfile=load old sha1s for tar]
[--overwritenewer=true over write newer in target;-on=]
[--nowubkf=no *.wubkf;-nb=]e
[--sourcefiles=list of source file path;short command  -s -t --modtimeonly;-sf=;]
[--targetfiles=list of source file path;short command  -s -t --modtimeonly;-tf=;]
[--modtimeonly=modify time only;short command  -s -t -sf -tf;]

[--hashdir=to sha1 hash dir;short command  sha1sfile(load old) sha1spwd;hashdir=]
[--hashsame=hashdir output file;hashsame]
[--verifydir=to sha1 hash check dir;-vd=;short command  sha1sfile sha1spwd]
[--findsamesha1files=sha1s file for find same sha1 files;short command  sha1spwd;-fss=]
[--sha1sfile=to decrypt aes encrypted file;short command  sha1spwd]
[--extractprefix=extract prefix;-ep=]
[--compressfile=file path;short command  sha1spwd;-cf=]
[--compressdir=dir path;short command  sha1spwd;-cd=]

[--cleandir=dir;-cd]
[--cleantest=clean dir test;-cdt]
[--cleanwubkf=dir;short command  time;-cbf=]
[--cleanbylist=file or directory of list file;may suffix tab;-cbl=]

search file:
[--copyoutdir=copy out dir; -co=, co=, co dir;]
[--size=min,max(byte);one can be empty;-b=, b=]
[--time=min,max(2024-11-12T23:11:12);one can be empty;-d=, d=]
[--pathregex=path regex;-pr=, pr=]
[--pathexclregex=path exclude regex;per=]
[--contentregex=content regex;-cr=, cr=]
[--ff=find file only, default true;-ff=, ff=]
[--fd=find directory only, default false;-fd=, fd=]
[--depth=search depth;depth=]
[--searchdir=search dir;empty is current folder;-sd=, sd=]
[--sort=0 no sort,1 sort by size,2 sort by modify time, 3 sort by name;sort=]

monitor folder change:
[--monitor=true monitor source folder files;short command  source target;-mon=;-mon]
[--timeloop=seconds to scan source to backup;short command  -s -t [--time];-tl=]

mdict source file operate:
mdx_source_rewrite mdx_source_file output_mdx_source_file [replace replace_find replace_with] [replaceall replaceall_find replaceall_with] [regexreplace regexreplace_find regexreplacea_with] [stdmdxurlreplace replaceall_find(1st group is url to std)]
mdx_source_unique [output output_mdx_source_file] to_unique_mdx_source_files
mdx_source_append mdx_source_file append_files [add_prefix string] [add_suffix string] [rename_space name] [replace replace_find replace_with] [replaceall replaceall_find replaceall_with]
mdx_source_from_tncnn old_format_file:<title>\\nctt\\n\\n output_mdx_source_file

other:
[DirHash|dh source|s=source_dir password|p=16_bytes_password]
[HashDirCompare|dhc verifydir|d=to_verify_dir hashfile=DirHash_result_file_path password|p=16_bytes_password]
[DirBackup|db source|s=source_dir target|t=target_dir bimerge|b=true|false contentcheck|c=true|false overwritenewer|o=true|false deletenotexists|d=true|false backuponlyexists|boe=true|false excluderegex|e=regex]
[bk s=source_dir t=target_dir]
[csl count_sorted_list_file]
[unicode output_all_unicode_save_path]
[spider save_path [urlregex=url_regex] download_site_url]
[spidertask save_path [urlregex=url_regex] download_site_url]
[mirrorsite save_path [urlregex=url_regex] download_site_url]
[dl [save_dir] download_site_urls [save name]]
[ls dir; list dir files with size date dir1_file0;]
[FullPathRename|fpr rename_fullpath_regex重命名查找正则表达式 full_path_regex_replace_with(#num)  search_file_expression]
[PathNameRename|pnr  rename_fullpath_regex重命名查找正则表达式 file_name_regex_replace_with(#num)  search_file_expression]
[FileNameAddTimeSuffixRename|fnatsr filename_add_time_repalce_regex_find regex_replace(<empty>for empty,repeat time suffix) search_file_expression]
[FileNameOrdinalNumberRename|pnonr filename_add_ordinal_number_repalce_regex_find regex_replace(<empty>for empty,repeat num suffix) search_file_expression]
[FileExtensionReplace|fer old_extension new_extension search_file_expression]
[FindFileReplaceContent|ffrc content_find_regex替换文件内容正则表达式_多行前缀(?ism) regex_replace_with(#num) search_file_expression]
[zip zip_archive_save_path search_file_expression]
[erase directory_to_erase;!!!every file in the folder will be erase!!!]
[SearchFileMove|sfm	seaarch_move_target_dir search_file_expression]
[cptask|cpt source_path target_path;it can be with size time cr pr;copy with task file for maybe break]
[cp source_path|path_regex target_path size=min,max time=min,max regex=path_regex content=regex]
[FileCopyRange source|s=start,end target|t=start,end source_file target_file]
[mv	source_path|source_regex target_path size=min,max time=min,max regex=path_regex content=regex]
[mvls lpath_list_file root_path target_path]
[rm  time|t=min,max size|s=min,max pathregex|pr=path_regex pathexclude|pe=path_exclude_regex nameregex|nr=file_or_directory_name_regex contentregex|cr=file_content_regex findfile|ff=true|false finddir|fd=true|false depth|d=directory_max_depth printout|po=true|false]
[cat file_path;]
[mkdir dir_path;]
[ml source_path target_path ]
[msl make_subdir_link_source_path target_path ]
[mslf make_subdir_link_force_source_path target_path ]
[del path;]
[cmp path1 path2;]
[sha1 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]
[sha256 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]
[sha512 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]
[md5 file_or_dir_paths save=save_file[#password] load=load_old_hash_file[#password]]
[createdd path size]
[rbn directory_for_find find_file_name;find file names replace by the newest file;]
[get [ra=true|false(default) reserve archive go package zip] [forceget] github_addr_or_list_file;get github packages]
[down github_addr_or_list_file;download github go packages]
[getl [ra=true|false(default) reserve archive go package zip]  [v= version for get] [forceget] github_addrs_or_list_file;get last release version github packages]
[lsv github_location  list out github go package version]
[getv [ra=true|false(default) reserve archive go package zip] [forceget] github_addr;vendor|vendor=true get go package to vender dir]
[fix [ra=true|false(default) reserve archive go package zip] [forceget] github_golang_package_addr;fix no exist go packages,it reserve list have cgo go files;]
[fixls [ra=true|false(default) reserve archive go package zip] [forceget] github_golang_package_addr;fix no or exist go packages]
[unzip [ra=true|false(default) reserve archive go package zip] github_golang_package_addrs_or_list_file]
[size files_list_file统计文件目录大小]
[lr find_line_regex replace_expr(#num) line_files行数据替换]
[gitc message_string提交到git仓库_多级仓库管理顶层同名目录名加.git]
[gitmvin (git仓库移动到当前目录, 多级仓库管理顶层同名目录名加.git)]
[gitmvout (git仓库移动到当前目录, 多级仓库管理顶层同名目录名加.git)]
[cu "字符串";显示字符串的unicode编码;]
[uc x(unicode_hex)|u(unicode_decimal);unicode编码显示为字符串;]
[goap go_analysis_package_dir(分析go包依赖并输出到包目录下面)]
[gotype go_analysis_package_type_dir(分析go包类型及函数)]
[goinherit go_analysis_package_type_dir(分析go包类型及函数)]
[gointerface go_analysis_package_interface_dir(分析go包类型及函数)]
[gopkgdep go_package_dependents_dir(分析go包类型及函数)]
[gocreatevender|gocv go_create_vender_package_dir]
[gozipmark mark_crrent_dir_zips_have_go_source_with_(go)]
[godirmark mark_crrent_subdirs_have_go_source_with_(go)]
[MarkDirByChildPathRegex|mdbcpr mark regex_for_current_dir]
[ListDirByChildPathRegex|ldbcpr regex_for_current_dir]
[dirname2filename dir_name_move_to_file_name_dir文件夹名字附加到文件名 search_file_parameter;short command dn2fn;]
[copyout copy_out_dir搜索并且复制出文件目录 search_file_parameter;short command co;]
[moveout move_out_dir搜索并移动出文件目录 search_file_parameter;short command mo;]
[FileSplitByEnter|fsbe [size=about number byte] file_path_to_split]
[FileSplitBySize|fsbs [size=number byte] file_path_to_split]
[FileMergeEnterJoin|fmej [output=outfile] to_join_file1...]
[FileMergeDirectJoin|fmdj [output=outfile] to_join_file1...]
[FileMerge|fm sep=seporate_text trim=trim_chars output=outfile to_join_file...]
[FileContentReplaceByRegex|fcrbr file_content_replace_file_path 查找正则表达式_多行前缀(?ism) 替换正则表达式#num]
[FilePathShowContent|fpsc file_path显示文件1MB内容路径 show_position文件数据位置]
[FilePathWriteTextContent|fpwtc file_path写文件1MB内容路径 position文件数据位置 text内容或者文件路径]
[FilePathWriteHexContent|fpwhc file_path写文件1MB内容路径 position文件数据位置 hextext内容或者文件路径]
[ftrunc file_path截断文件内容路径 show_position文件数据结束位置]
[fcopyout source_file_path文件路径 文件数据开始位置 文件数据结束位置 复制出文件路径]
[fcopyin target_file_path被写文件路径 被写文件数据开始位置 被写文件数据结束位置 要复制的源文件路径]
[fgen replace_content_regex_find文件生成模板查找正则表达式 regex_replace_with#num_` + "`" + `隔开_可以是列表文件每行新文件名:替换字符串 template_file]
[frdl files_read_index_line_line_number file...]
[xtt2mdx xuetutu_page_html_dir output_mdx_source_path]
[listuni to_uniuqe_file [out_file]]
[listsortuni to_sort_unique_file [out_file]]
[liststat to_sort_file [out_file]]
[listrm regex_for_remove to_sort_file [out_file]]
[listreserve regex_for_reserve to_sort_file [out_file]]
[distat dir_size_stat_path]
[disize dir_size_dir_path]
[digitsize git_dir_size_dir_path]
[dicsm compare_size_modtime_directory1 directory2]
[DirCompare|dicmp directory1 directory2]
[dich compare_hash_only_directory1 directory2]
[dicttcmp directory2 directory2; directory file content compare]
[fiprefixmaxlen|fipm file_line_prefix_max_length_prefix file]
[filinemaxlen|film file_line_max_length_file]
[dehex decode_hex_string|hex_string_path]
[hex encode_hex_string|file_path]
[dedec decode_decemal_string|dec_string_path]
[dec encode_decemal_string|dec_string_path]
[deb64 decode_base64_string|base64_path]
[b64 encode_base64_string|base64_path]
[playpcmhex hex_pcm_data_or_file SampleRate=44100]
[playpcmdec dec_pcm_data_or_file SampleRate=44100]
[playpcm file_pcm_data SampleRate=44100]
[playpcmb64 base64.__pcm_data_or_file SampleRate=44100]
[wavfreq wav_file threshold=0.001]
[wavfilt1freq wavfile SampleRate=采样率 filtfreq=滤除频率 Q=品质因数 save=wavepath]
[wavfiltfreqrange wavfile SampleRate=采样率 freqlow=带宽下限频率 freqhi=带宽上限频率 Q=品质因数 save=wavepath]
[pcmhexfilt1freq  pcmdata_pcmfile SampleRate=采样率 filtfreq=滤除频率 Q=品质因数 save=wavepath]
[pcmdecfilt1freq  pcmdata_pcmfile SampleRate=采样率 filtfreq=滤除频率 Q=品质因数 save=wavepath]
[pcmhexfiltfreqrange  pcmdata_pcmfile SampleRate=采样率 freqlow=带宽下限频率 freqhi=带宽上限频率 Q=品质因数 save=wavepath]
[pcmdecfiltfreqrange pcmdata_pcmfile SampleRate=采样率 freqlow=带宽下限频率 freqhi=带宽上限频率 Q=品质因数 save=wavepath]
[http  port=80 path=file_or_content (addresss /uplod for upload) (/linereceive for receive line to text file.)]
[https  port=443 path=file_or_content (addresss /uplod for upload) (/linereceive for receive line to text file.)]
[sha1filecmp sha1file1(lien_format:file[tab]sha1) sha1file2]
[dircmp dir1 dir2]
[DirSumSha256 dir]
[DirCmpOutFullFile|dcoff dir1 dir2]
[FileKeyValFindNoVal|fkvfnv filepath]
[FileKeyValAllValUnique|fkkvavu filepath]
[FileKeyValAllKeyVal|fkvakv	filepath]
[FileKeyValReverseKeyValueSamePre|fkvrkvsp filepath]
[FileKeyValReverseKeyValue|fkvrkv filepath]
[FileKeyValKeySamePre|fkvksp filepath]
[FileLinesRemoveRepeat|flrr filepath]
[FileLinesRemoveRepeatSort|flrrs filepath]
[FileLinesRegexFilter|flrf filepath regex
[FileLinesRegexFilterSort|flrfs filepath regex]
[FileLinesRegexRemove|flrrm filepath regex]
[FileLinesRegexRemoveSort|flrrms filepath regex]
[FileLinesRegexReplaceWithExpr|flrrwe regex replaceRegexExpress filepath...]
[FileLinesCompare|flc filepath1 filepath2]
[FileLinesUnique|flu filepath]
[FileLinesStatItemCount|flsic filepath]
[FileLinesSortUnique|flsu filepath]
[FileLinesRegexMatchDeleteUnique|flrmd filepath regex]
[FileLinesRegexMatchReserveUnique|flrmr filepath regex]
[FileTableSortColumn|ftsc filepath sep col]
[FileTableRegexFilter|ftrf filepath sep  regex col]
[FileTableRegexRemove|ftrr filepath sep  regex col]
[FileTableDeleteColumn|ftdc filepath sep  col]
[FileTableExchangeColumn|ftec filepath sep colfrom colto]
[FileRemoveLineByFileLines|frlbfl filepath remove_lines_filepath]

[FileTableUnique|ftu to_uniuqe_file colum [out_file]]
[FileTableSortUnique|ftsu to_sort_unique_file colum [out_file]]
[FileTableStatItemCount|ftsic to_sort_file colum [out_file]]
[FileTableRegexMatchDelete|ftrmd regex_for_remove to_sort_file colum [out_file]]
[FileTableRegexMatchReserve|ftrmr regex_for_reserve to_sort_file colum [out_file]]

[MemIndexDirHttp|idh dir_索引目录并启动网页搜索]
[MemIndexDirHttps|idhs dir_索引目录并启动网页搜索]
[enflate file_path [out_file_path]]
[deflate file_path [out_file_path]]
[enxz file_path [out_file_path]]
[dexz file_path [out_file_path]]
[DirFilesToStringAndJoin|dftsj dir]
[FilesToStringAndJoin|ftsj filen...]
[FilesJoin|fj filen...]
[FileSplit|fs sepsize filen...]
[GenerateGoBaseObjectTypeDoFunc|ggbotdf Type1|Type2|... BaseBaseRet [ErrRet=] [[ObjectTypePrefix] [ObjObjRet=] [ObjsObjRet=] [ObjObjsRet=] [ObjsObjsRet=] [ObjBaseRet=] [ObjsBasesRet=] [ObjsBaseRet=] [ObjBasesRet=] [BaseObjRet=] [BasesObjsRet=] [BasesObjRet=] [BaseObjsRet=] [BaseBaseRet=] [BasesBasesRet=] [BasesBaseRet=] [BaseBasesRet=] [ObjNilRet=] [BaseNilRet=] [NilObjRet=] [NilBaseRet=] ]
[GenerateGoBaseTypeDoFunc|ggbtdf Type1|Type2|... BaseBaseRet [BasesBasesRet] [BasesBaseRet] [BaseBasesRet] [ErrRet=]  [BaseNilRet=] [BasesNilRet=] [NilBaseRet=] [NilBasesRet=] ]
[ReplaceManyTimes|rmt file_be_replace replace_find_and_repplace_with_file(Find|Regex=\nReplace=[#1 is regex match 1...]\n...)]
[enflate filepath [outfilepath]]
[deflate filepath [outfilepath]]
[enxz filepath [outfilepath]]
[dexz filepath [outfilepath]]
[CharsetUnique|csu text|textfile]
[CharsetExclude|cse source_text|file exluce_chars|file]
[CharsetMerge|csm text_or_text|file...]
[CharsetRegexString|csrs charset]
[CharsetIntersect|csi text1 text2...]
[CharsetRange|csr 左边起始字符或者unicode值-左边结束字符或者unicode值]
[CharsetToRange|cstr charset_text|file]
[TextLineUnique|csu text|textfile]
[TextLineExclude|cse source_text|file exluce_chars|file]
[TextLineMerge|csm text_or_text|file...]
[TextLineIntersect|csi text|file text|file...]
[ArrangeN|an arrange_number items_text|file_seporate_by_,| |\n|\t; [seporate_symbol]]
[CombineN|cn combine_number items_text|file_seporate_by_,| |\n|\t; [seporate_symbol]]
[Help find]
[version show_version]
source directory's wubkignore.rules file:
	#:注解
	-:删除文件路径正则表达式
	+:从删除文件中保留路径正则表达式
	-d dirRegex:删除目录路径正则表达式
	+d dirRegex:从删除目录中保留路径正则表达式
	-w fileRegex ` + "`" + ` repWithOfDir:匹配文件删除替换规则目录路径正则表达式
	+w fileRegex:匹配文件删除替换规则目录匹配保留路径正则表达式
	-p :删除路径
	+p :保留路径
example:
wu -s=. -t=D:/test4/ --sha1check=true --sha1spwd=1111111111111612
wu -s=. -t=D:/test4/ --bimerge=true
wu -s=. -t=D:/test4/ --cleantarget=true
wu -s=. -t=D:/test4/ --overwritenewer=true
wu --hashdir=. --sha1spwd=1111111111111612
wu --veryfydir=. --sha1sfile="a.sha1s.wu.zflat" --sha1spwd=1111111111111612
wu --comparesha1sfile="a.sha1s.wu.zflat" --sha1sfile="b.sha1s.wu" --sha1spwd=1111111111111612
wu --sha1sfile="a.sha1s.wu.zflat" --sha1spwd=1111111111111612
wu --extractprefix=dir/ --sha1sfile="a.sha1s.wu.zflat" --sha1spwd=1111111111111612
wu --cleandir=.
wu -s=. -co=F:/aa -b=2000, -d=2025-01-12T11:11:11,
wu -sd=F:/aa -pr=exe -b=2000, -d=2025-01-12T11:11:11,
wu -s=. -t=D:/test4/ -mon
wu -s=. -t=D:/test4/ -tl=120
by wlb uwlb@qq.com 20240819-20260308
wlb软件交流QQ群:626303483
`
	if len(os.Args) == 1 {
		fmt.Println(help)
		return
	}
	var fixfromtm time.Time
	var findsamesha1files, sha1spwd2, comparesha1sfile, exclsrcpaths, srcs, tars, getlinks, fixlinks, sha1ps, sha256ps, sha512ps, md5ps []string
	var src, tar, cleandir, cleandirtest, sha1spwd, hashdir, verifydir, sha1sfile, srcaesfile, taraesfile, copyoutdir, pathregex, nameregex, contentregex, searchdir, extractprefix, cleanwubkf, cleanbylist, compressfile, compressdir, sourefiles, targetfiles, erasedir, cpsrc, cptar, cat, catpath, mkdir, mkdirpath, del, delpath, cmpop, get, getl, getlfindv, getv, fix, pathexclregex, zip, repath, repath_repw, rcfind, rcrep, rcgfind, rcgrpw, rcgtpl, vendorpath string
	var bimerge, cleantarget, cttcmp, sha1check, overwritenewer, monitor, showparam, nowubkf, modtimeonly, ff, fd, rvpkg, forceget, showv bool
	var dirname2filenamedir, moveoutdir string
	var sizemin, sizemax, timeloop, depth int64 = 0, math.MaxInt64, 0, math.MaxInt64
	var timemin, timemax time.Time = time.Unix(0, 0), time.Unix(math.MaxInt64/2, 0)
	var unknows []string
	var sortp int
	var fnrepts_find, fnrepts_repw string
	var fnrepns_find, fnrepns_repw string
	var fileextrep_old, fileextrep_new string
	var ren_find, ren_repw string
	ff = true
	switch os.Args[1] {
	case "DirHashCompare","dhc":
		var verifydir, hashfile, sha1spwd string
		for _, arg:=range os.Args[2:] {
			if spre(arg,"verifydir=") {
				verifydir=arg[len("verifydir="):]
			}else if spre(arg,"d=") {
				verifydir=arg[len("d="):]
			}else if spre(arg,"hashfile=") {
				hashfile=arg[len("hashfile="):]
			}else if spre(arg,"h=") {
				hashfile=arg[len("h="):]
			}else if spre(arg,"password=") {
				sha1spwd=arg[len("password="):]
			}else if spre(arg,"p=") {
				sha1spwd=arg[len("p="):]
			}
		}
		deam := make(map[string]string, 0)
		if hashfile != "" {
			ent, ente := ioutil.ReadFile(hashfile)
			if ente != nil {
				fmt.Println(ente.Error())
				return
			}
			var decrypted []byte
			if strings.HasSuffix(hashfile, ".txt") == false {
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake != nil {
					fmt.Println(ake.Error())
					return
				}
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				decrypted = make([]byte, len(ent))
				stream.XORKeyStream(decrypted, ent)
				if strings.HasSuffix(hashfile, ".zflat") {
					decrypted = wu.FlateDecode(nil, decrypted)
				}
			} else {
				decrypted = ent
			}
			ls := strings.Split(string(decrypted), "\n")
			for _, li := range ls {
				tiso := strings.Split(li, "\t")
				if len(tiso) == 2 {
					deam[tiso[0]] = tiso[1]
				}
			}
		}

		if verifydir == "" {
			fmt.Println("verifydir empty error")
			return
		}

		verifydir = wu.StdDir(verifydir)
		testf, testfe := os.OpenFile(verifydir+"src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
		if testfe != nil {
			fmt.Println("Source folder create file error", testfe)
			return
		} else {
			testf.Close()
			os.Remove(verifydir + "src_test_create.sha1s.wu.zflat")
		}
		notsamebm := make(map[string]string, 0)
		newbm := make(map[string]string, 0)
		var notsameb, newb []byte
		rt := time.Now()
		var nowcnt int
		allfs := make(map[string]bool, 0)
		notsameb = append(notsameb, []byte("not same with old sha1s:\n")...)
		newb = append(newb, []byte("\n\n\nnews:\n")...)
		VerifyFolderSha1(verifydir, verifydir, notsamebm, newbm, &rt, &nowcnt, deam, allfs, nil)

		nsks := []string{}
		for k, _ := range notsamebm {
			nsks = append(nsks, k)
		}
		sort.Strings(nsks)
		for _, k := range nsks {
			notsameb = append(notsameb, []byte(k+"\t"+notsamebm[k]+"\n")...)
		}
		notsameb = append(notsameb, newb...)
		nks := []string{}
		for k, _ := range newbm {
			nks = append(nks, k)
		}
		sort.Strings(nks)
		for _, k := range nks {
			notsameb = append(notsameb, []byte(k+"\t"+newbm[k]+"\n")...)
		}
		olddels := []byte("\n\n\nonly in old:\n")
		notsameb = append(notsameb, olddels...)
		deamks := []string{}
		for k, _ := range deam {
			if allfs[k] == false {
				deamks = append(deamks, k)
			}
		}
		sort.Strings(deamks)
		for _, k := range deamks {
			notsameb = append(notsameb, []byte(k+"\t"+deam[k]+"\n")...)
		}
		bs1 := append(notsameb, newb...)
		bs1 = append(bs1, olddels...)
		rltm := IsoTimeFileName()
		ioutil.WriteFile(hashdir+rltm+".verified.wu.txt", bs1, 0666)
		if sha1spwd != "" {
			bs1 = wu.FlateEncode(nil, bs1, 9)
			if len(sha1spwd) != 16 {
				fmt.Println("password size should be 16 byte.")
				return
			}
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				fmt.Println(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			encrypted := make([]byte, len(bs1))
			stream.XORKeyStream(encrypted, bs1)
			ioutil.WriteFile(hashdir+rltm+".verified.wu.zflat", encrypted, 0666)
		}
		fmt.Println("verify folder sha1s ok.")
		return
	case "DirHash","dh":
		var hashdir,sha1spwd string
		for _, arg:=range os.Args[2:] {
			if spre(arg, "source=") {
				hashdir=arg[len("source="):]
			}else if spre(arg, "s=") {
				hashdir=arg[len("s="):]
			}else if spre(arg, "password=") {
				sha1spwd=arg[len("password="):]
			}else if spre(arg, "p=") {
				sha1spwd=arg[len("p="):]
			}
		}
		hashdir = distd(hashdir)
		testf, testfe := os.OpenFile(hashdir+"src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
		if testfe != nil {
			fmt.Println("Source folder create file error", testfe)
			//return
			testf, testfe = os.OpenFile(appdir()+"/src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
			if testfe != nil {
				fmt.Println("Source folder create file error", testfe)
				return
			} else {
				testf.Close()
				os.Remove(hashdir + "src_test_create.sha1s.wu.zflat")
			}
		} else {
			testf.Close()
			os.Remove(hashdir + "src_test_create.sha1s.wu.zflat")
		}

		deam := make(map[string]string, 0)
		if sha1sfile != "" {
			ent, ente := ioutil.ReadFile(sha1sfile)
			if ente != nil {
				fmt.Println(ente.Error())
				return
			}
			var decrypted []byte
			if strings.HasSuffix(sha1sfile, ".txt") == false {
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake != nil {
					fmt.Println(ake.Error())
					return
				}
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				decrypted = make([]byte, len(ent))
				stream.XORKeyStream(decrypted, ent)
				if strings.HasSuffix(sha1sfile, ".zflat") {
					decrypted = wu.FlateDecode(nil, decrypted)
				}
			} else {
				decrypted = ent
			}
			ls := strings.Split(string(decrypted), "\n")
			for _, li := range ls {
				tiso := strings.Split(li, "\t")
				if len(tiso) == 2 {
					deam[tiso[0]] = tiso[1]
				}
			}
		}
		fsham := []byte{}
		rt := time.Now()
		var nowcnt int
		GetFolderSha1(hashdir, hashdir, &fsham, &rt, &nowcnt, deam)
		if die(hashdir) {
			if wu.FolderExists(hashdir) == false {
				hashdir = wu.AppDir()
			}
		}
		var savepath string
		if sha1spwd != "" {
			fsham = wu.FlateEncode(nil, fsham, 9)
			if len(sha1spwd) != 16 {
				fmt.Println("password size should be 16 byte.")
				return
			}
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				fmt.Println(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			encrypted := make([]byte, len(fsham))
			stream.XORKeyStream(encrypted, fsham)
			savepath:=hashdir+dina(hashdir)+IsoTimeFileName()+".sha1s.wu.zflat"
			ioutil.WriteFile(savepath, encrypted, 0666)
		} else {
			savepath=hashdir+dina(hashdir)+IsoTimeFileName()+".sha1s.wu.txt"
			ioutil.WriteFile(savepath, fsham, 0666)
		}
		fmt.Println("dir got sha1 saved to", savepath)
		return
	case "DirBackup","db":
		var source,target string
		bimerge:="false"
		contentcheck:="true"
		orverwritenewer:="false"
		deletenotexists:="true"
		backuponlyexists:="false"
		var excluderegex string
		for _,arg:=range os.Args[2:] {
			if spre(arg,"source=") {
				source=arg[len("source="):]
			}else if spre(arg,"s=") {
				source=arg[len("s="):]
			}else if spre(arg,"target=") {
				target=arg[len("target="):]
			}else if spre(arg,"t=") {
				target=arg[len("t="):]
			}else if spre(arg,"bimerge=") {
				bimerge=arg[len("bimerge="):]
			}else if spre(arg,"b=") {
				bimerge=arg[len("b="):]
			}else if spre(arg,"contentcheck=") {
				contentcheck=arg[len("contentcheck="):]
			}else if spre(arg,"c=") {
				contentcheck=arg[len("c="):]
			}else if spre(arg,"orverwritenewer=") {
				orverwritenewer=arg[len("orverwritenewer="):]
			}else if spre(arg,"o=") {
				orverwritenewer=arg[len("o="):]
			}else if spre(arg,"deletenotexists=") {
				deletenotexists=arg[len("deletenotexists="):]
			}else if spre(arg,"d=") {
				deletenotexists=arg[len("d="):]
			}else if spre(arg,"backuponlyexists=") {
				backuponlyexists=arg[len("backuponlyexists="):]
			}else if spre(arg,"boe=") {
				backuponlyexists=arg[len("boe="):]
			}else if spre(arg,"excluderegex=") {
				excluderegex=arg[len("excluderegex="):]
			}else if spre(arg,"er=") {
				excluderegex=arg[len("er="):]
			}else if spre(arg,"e=") {
				excluderegex=arg[len("e="):]
			}
		}
		er:=dibk(source, target, sb(bimerge), sb(contentcheck), sb(orverwritenewer), sb(deletenotexists), sb(backuponlyexists), excluderegex)
		if er!=nil {
			pr(er)
		}
		fmt.Println("备份完成")
		return
	case "cp":
		var srcdir,tardir, tm,size,pathregex,pathexclude,nameregex,contentregex string
		findfile:="true"
		finddir:="true"
		printout:="false"
		depth:="99999999"
		for _,arg:=range os.Args[2:] {
			if spre(arg,"srcdir=") {
				srcdir=arg[len("srcdir="):]
			}else if spre(arg,"sd=") {
				srcdir=arg[len("sd="):]
			}else if spre(arg,"targetdir=") {
				tardir=arg[len("targetdir="):]
			}else if spre(arg,"td=") {
				tardir=arg[len("td="):]
			}else if spre(arg,"time=") {
				tm=arg[len("time="):]
			}else if spre(arg,"t=") {
				tm=arg[len("t="):]
			}else if spre(arg,"size=") {
				size=arg[len("size="):]
			}else if spre(arg,"s=") {
				size=arg[len("s="):]
			}else if spre(arg,"pathregex=") {
				pathregex=arg[len("pathregex="):]
			}else if spre(arg,"pr=") {
				pathregex=arg[len("pr="):]
			}else if spre(arg,"pathexclude=") {
				pathexclude=arg[len("pathexclude="):]
			}else if spre(arg,"pe=") {
				pathexclude=arg[len("pe="):]
			}else if spre(arg,"nameregex=") {
				nameregex=arg[len("nameregex="):]
			}else if spre(arg,"nr=") {
				nameregex=arg[len("nr="):]
			}else if spre(arg,"contentregex=") {
				contentregex=arg[len("contentregex="):]
			}else if spre(arg,"cr=") {
				contentregex=arg[len("cr="):]
			}else if spre(arg,"findfile=") {
				findfile=arg[len("findfile="):]
			}else if spre(arg,"ff=") {
				findfile=arg[len("ff="):]
			}else if spre(arg,"finddir=") {
				finddir=arg[len("finddir="):]
			}else if spre(arg,"fd=") {
				finddir=arg[len("fd="):]
			}else if spre(arg,"printout=") {
				printout=arg[len("printout="):]
			}else if spre(arg,"po=") {
				printout=arg[len("po="):]
			}else if spre(arg,"depth=") {
				depth=arg[len("depth="):]
			}else if spre(arg,"d=") {
				depth=arg[len("d="):]
			}
		}
		if tm!="" || size!="" || pathregex!="" || pathexclude!="" || nameregex!="" || contentregex!="" || findfile!="" || finddir!="" {
			var pathregexre,pathexcludere,nameregexre,contentregexre *regexp.Regexp
			if pathregex != "" {
				var er error
				pathregexre, er = regexp.Compile(pathregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if pathexclude != "" {
				var er error
				pathexcludere = regexp.MustCompile(pathexclude)
				if er != nil {
					lp(er)
					return
				}
			}
			if nameregex != "" {
				var er error
				nameregexre = regexp.MustCompile(nameregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if contentregex != "" {
				var er error
				contentregexre = regexp.MustCompile(contentregex)
				if er != nil {
					lp(er)
					return
				}
			}
			ffs := []string{}
			tmin,tmax:=intmrg(tm)
			smin,smax:=insi(size)
			//fmt.Println("time min",tmin,"time max", tmax, "size min", smin,"size max", smax, "path regex", pathregex, "path exclude", pathexclude, "name regex", nameregex, "content regex", contentregex,"find file", sb(findfile),"find dir", sb(finddir),"print out", sb(printout),"depth", sI(depth))
			srcdir=distd(srcdir)
			tardir=distd(tardir)
			disearch(srcdir, tmin,tmax, smin,smax, pathregexre,pathexcludere,nameregexre,contentregexre,sb(findfile),sb(finddir),sb(printout),sI(depth), &ffs, nil, nil)
			for _, f8 := range ffs {
				target:=tardir+f8[len(srcdir):]
				pr("复制文件:", f8,"到", target)
				mve:=ficp(f8,target)
				if mve!=nil {
					pr("复制文件错误",mve)
				}
			}
			pr("总共复制文件:" + Is(len(ffs)) + "个")
		}else{
			pr("参数错误")
		}
		return
	case "mv":
		var srcdir,tardir, tm,size,pathregex,pathexclude,nameregex,contentregex string
		findfile:="true"
		finddir:="true"
		printout:="false"
		depth:="99999999"
		for _,arg:=range os.Args[2:] {
			if spre(arg,"srcdir=") {
				srcdir=arg[len("srcdir="):]
			}else if spre(arg,"sd=") {
				srcdir=arg[len("sd="):]
			}else if spre(arg,"targetdir=") {
				tardir=arg[len("targetdir="):]
			}else if spre(arg,"td=") {
				tardir=arg[len("td="):]
			}else if spre(arg,"time=") {
				tm=arg[len("time="):]
			}else if spre(arg,"t=") {
				tm=arg[len("t="):]
			}else if spre(arg,"size=") {
				size=arg[len("size="):]
			}else if spre(arg,"s=") {
				size=arg[len("s="):]
			}else if spre(arg,"pathregex=") {
				pathregex=arg[len("pathregex="):]
			}else if spre(arg,"pr=") {
				pathregex=arg[len("pr="):]
			}else if spre(arg,"pathexclude=") {
				pathexclude=arg[len("pathexclude="):]
			}else if spre(arg,"pe=") {
				pathexclude=arg[len("pe="):]
			}else if spre(arg,"nameregex=") {
				nameregex=arg[len("nameregex="):]
			}else if spre(arg,"nr=") {
				nameregex=arg[len("nr="):]
			}else if spre(arg,"contentregex=") {
				contentregex=arg[len("contentregex="):]
			}else if spre(arg,"cr=") {
				contentregex=arg[len("cr="):]
			}else if spre(arg,"findfile=") {
				findfile=arg[len("findfile="):]
			}else if spre(arg,"ff=") {
				findfile=arg[len("ff="):]
			}else if spre(arg,"finddir=") {
				finddir=arg[len("finddir="):]
			}else if spre(arg,"fd=") {
				finddir=arg[len("fd="):]
			}else if spre(arg,"printout=") {
				printout=arg[len("printout="):]
			}else if spre(arg,"po=") {
				printout=arg[len("po="):]
			}else if spre(arg,"depth=") {
				depth=arg[len("depth="):]
			}else if spre(arg,"d=") {
				depth=arg[len("d="):]
			}
		}
		if tm!="" || size!="" || pathregex!="" || pathexclude!="" || nameregex!="" || contentregex!="" || findfile!="" || finddir!="" {
			var pathregexre,pathexcludere,nameregexre,contentregexre *regexp.Regexp
			if pathregex != "" {
				var er error
				pathregexre, er = regexp.Compile(pathregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if pathexclude != "" {
				var er error
				pathexcludere = regexp.MustCompile(pathexclude)
				if er != nil {
					lp(er)
					return
				}
			}
			if nameregex != "" {
				var er error
				nameregexre = regexp.MustCompile(nameregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if contentregex != "" {
				var er error
				contentregexre = regexp.MustCompile(contentregex)
				if er != nil {
					lp(er)
					return
				}
			}
			ffs := []string{}
			tmin,tmax:=intmrg(tm)
			smin,smax:=insi(size)
			//fmt.Println("time min",tmin,"time max", tmax, "size min", smin,"size max", smax, "path regex", pathregex, "path exclude", pathexclude, "name regex", nameregex, "content regex", contentregex,"find file", sb(findfile),"find dir", sb(finddir),"print out", sb(printout),"depth", sI(depth))
			srcdir=distd(srcdir)
			tardir=distd(tardir)
			disearch(srcdir, tmin,tmax, smin,smax, pathregexre,pathexcludere,nameregexre,contentregexre,sb(findfile),sb(finddir),sb(printout),sI(depth), &ffs, nil, nil)
			for _, f8 := range ffs {
				target:=tardir+f8[len(srcdir):]
				pr("移动文件:", f8,"到", target)
				mve:=fimv(f8,target)
				if mve!=nil {
					pr("移动文件错误",mve)
				}
			}
			pr("总共移动文件:" + Is(len(ffs)) + "个")
		}else{
			pr("参数错误")
		}
		return
	case "rm":
		var srcdir,tm,size,pathregex,pathexclude,nameregex,contentregex string
		findfile:="true"
		finddir:="true"
		printout:="false"
		depth:="99999999"
		for _,arg:=range os.Args[2:] {
			if spre(arg,"srcdir=") {
				srcdir=arg[len("srcdir="):]
			}else if spre(arg,"sd=") {
				srcdir=arg[len("sd="):]
			}else if spre(arg,"time=") {
				tm=arg[len("time="):]
			}else if spre(arg,"t=") {
				tm=arg[len("t="):]
			}else if spre(arg,"size=") {
				size=arg[len("size="):]
			}else if spre(arg,"s=") {
				size=arg[len("s="):]
			}else if spre(arg,"pathregex=") {
				pathregex=arg[len("pathregex="):]
			}else if spre(arg,"pr=") {
				pathregex=arg[len("pr="):]
			}else if spre(arg,"pathexclude=") {
				pathexclude=arg[len("pathexclude="):]
			}else if spre(arg,"pe=") {
				pathexclude=arg[len("pe="):]
			}else if spre(arg,"nameregex=") {
				nameregex=arg[len("nameregex="):]
			}else if spre(arg,"nr=") {
				nameregex=arg[len("nr="):]
			}else if spre(arg,"contentregex=") {
				contentregex=arg[len("contentregex="):]
			}else if spre(arg,"cr=") {
				contentregex=arg[len("cr="):]
			}else if spre(arg,"findfile=") {
				findfile=arg[len("findfile="):]
			}else if spre(arg,"ff=") {
				findfile=arg[len("ff="):]
			}else if spre(arg,"finddir=") {
				finddir=arg[len("finddir="):]
			}else if spre(arg,"fd=") {
				finddir=arg[len("fd="):]
			}else if spre(arg,"printout=") {
				printout=arg[len("printout="):]
			}else if spre(arg,"po=") {
				printout=arg[len("po="):]
			}else if spre(arg,"depth=") {
				depth=arg[len("depth="):]
			}else if spre(arg,"d=") {
				depth=arg[len("d="):]
			}
		}
		if srcdir!="" || tm!="" || size!="" || pathregex!="" || pathexclude!="" || nameregex!="" || contentregex!="" || findfile!="" || finddir!="" {
			var pathregexre,pathexcludere,nameregexre,contentregexre *regexp.Regexp
			if pathregex != "" {
				var er error
				pathregexre, er = regexp.Compile(pathregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if pathexclude != "" {
				var er error
				pathexcludere = regexp.MustCompile(pathexclude)
				if er != nil {
					lp(er)
					return
				}
			}
			if nameregex != "" {
				var er error
				nameregexre = regexp.MustCompile(nameregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if contentregex != "" {
				var er error
				contentregexre = regexp.MustCompile(contentregex)
				if er != nil {
					lp(er)
					return
				}
			}
			ffs := []string{}
			tmin,tmax:=intmrg(tm)
			smin,smax:=insi(size)
			//fmt.Println("time min",tmin,"time max", tmax, "size min", smin,"size max", smax, "path regex", pathregex, "path exclude", pathexclude, "name regex", nameregex, "content regex", contentregex,"find file", sb(findfile),"find dir", sb(finddir),"print out", sb(printout),"depth", sI(depth))
			disearch(srcdir, tmin,tmax, smin,smax, pathregexre,pathexcludere,nameregexre,contentregexre,sb(findfile),sb(finddir),sb(printout),sI(depth), &ffs, nil, nil)
			for _, f8 := range ffs {
				wpr("delete:", f8)
				if wu.FileExists(f8) {
					rme:=os.Remove(f8)
					if rme!=nil {
						pr("删除失败",rme,"path",f8)
					}
				} else {
					rme:=os.RemoveAll(f8)
					if rme!=nil {
						pr("删除失败",rme,"path",f8)
					}
				}
			}
			pr("总共删除:" + Is(len(ffs)) + "个")
		}
		return
	case "s":
		var srcdir, tm,size,pathregex,pathexclude,nameregex,contentregex string
		findfile:="true"
		finddir:="true"
		printout:="true"
		depth:="99999999"
		for _,arg:=range os.Args[2:] {
			if spre(arg,"sourcedir=") {
				srcdir=arg[len("sourcedir="):]
			}else if spre(arg,"sd=") {
				srcdir=arg[len("sd="):]
			}else if spre(arg,"time=") {
				tm=arg[len("time="):]
			}else if spre(arg,"t=") {
				tm=arg[len("t="):]
			}else if spre(arg,"size=") {
				size=arg[len("size="):]
			}else if spre(arg,"s=") {
				size=arg[len("s="):]
			}else if spre(arg,"pathregex=") {
				pathregex=arg[len("pathregex="):]
			}else if spre(arg,"pr=") {
				pathregex=arg[len("pr="):]
			}else if spre(arg,"pathexclude=") {
				pathexclude=arg[len("pathexclude="):]
			}else if spre(arg,"pe=") {
				pathexclude=arg[len("pe="):]
			}else if spre(arg,"nameregex=") {
				nameregex=arg[len("nameregex="):]
			}else if spre(arg,"nr=") {
				nameregex=arg[len("nr="):]
			}else if spre(arg,"contentregex=") {
				contentregex=arg[len("contentregex="):]
			}else if spre(arg,"cr=") {
				contentregex=arg[len("cr="):]
			}else if spre(arg,"findfile=") {
				findfile=arg[len("findfile="):]
			}else if spre(arg,"ff=") {
				findfile=arg[len("ff="):]
			}else if spre(arg,"finddir=") {
				finddir=arg[len("finddir="):]
			}else if spre(arg,"fd=") {
				finddir=arg[len("fd="):]
			}else if spre(arg,"printout=") {
				printout=arg[len("printout="):]
			}else if spre(arg,"po=") {
				printout=arg[len("po="):]
			}else if spre(arg,"depth=") {
				depth=arg[len("depth="):]
			}else if spre(arg,"d=") {
				depth=arg[len("d="):]
			}
		}
		if tm!="" || size!="" || pathregex!="" || pathexclude!="" || nameregex!="" || contentregex!="" || findfile!="" || finddir!="" {
			var pathregexre,pathexcludere,nameregexre,contentregexre *regexp.Regexp
			if pathregex != "" {
				var er error
				pathregexre, er = regexp.Compile(pathregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if pathexclude != "" {
				var er error
				pathexcludere = regexp.MustCompile(pathexclude)
				if er != nil {
					lp(er)
					return
				}
			}
			if nameregex != "" {
				var er error
				nameregexre = regexp.MustCompile(nameregex)
				if er != nil {
					lp(er)
					return
				}
			}
			if contentregex != "" {
				var er error
				contentregexre = regexp.MustCompile(contentregex)
				if er != nil {
					lp(er)
					return
				}
			}
			tmin,tmax:=intmrg(tm)
			smin,smax:=insi(size)
			//fmt.Println("time min",tmin,"time max", tmax, "size min", smin,"size max", smax, "path regex", pathregex, "path exclude", pathexclude, "name regex", nameregex, "content regex", contentregex,"find file", sb(findfile),"find dir", sb(finddir),"print out", sb(printout),"depth", sI(depth))
			disearch(srcdir, tmin,tmax, smin,smax, pathregexre,pathexcludere,nameregexre,contentregexre,sb(findfile),sb(finddir),sb(printout),sI(depth), nil, nil, nil)
			pr("查找文件完毕")
		}
		return
	case "FileCopyRange", "fcr":
		var source_begin, source_end int64
		var target_begin, target_end int64
		for _, arg := range os.Args[2:] {
			if spre(arg, "source=") {
				if si(arg, ",") == -1 {
					E("源文件位置参数错误")
				}
				lis := rss(",", arg[len("source="):])
				source_begin = sd(lis[0])
				source_end = sd(lis[1])
			} else if spre(arg, "s=") {
				if si(arg, ",") == -1 {
					E("源文件位置参数错误")
				}
				lis := rss(",", arg[len("s="):])
				source_begin = sd(lis[0])
				source_end = sd(lis[1])
			} else if spre(arg, "target=") {
				if si(arg, ",") == -1 {
					E("目标文件位置参数错误")
				}
				lis := rss(",", arg[len("target="):])
				target_begin = sd(lis[0])
				target_end = sd(lis[1])
			} else if spre(arg, "t=") {
				if si(arg, ",") == -1 {
					E("目标文件位置参数错误")
				}
				lis := rss(",", arg[len("t="):])
				target_begin = sd(lis[0])
				target_end = sd(lis[1])
			}
		}
		source := os.Args[len(os.Args)-2]
		target := os.Args[len(os.Args)-1]
		srcf, srcfe := os.OpenFile(source, os.O_RDONLY, 0666)
		if srcfe == nil {
			srcend, _ := srcf.Seek(0, os.SEEK_END)
			if source_end == 0 {
				source_end = srcend
			}
			srcf.Seek(0, os.SEEK_SET)
			tarf, tarfe := os.OpenFile(target, os.O_WRONLY, 0666)
			if tarfe != nil {
				E("target open error", tarfe)
			}
			tarend, _ := tarf.Seek(0, os.SEEK_END)
			if target_end == 0 {
				target_end = tarend
			}
			tarf.Seek(0, os.SEEK_SET)
			if tarend != target_end {
				if target_end-target_begin != source_end-source_begin {
					E("数据大小不匹配")
				}
			}
			tarf.Seek(target_begin, os.SEEK_SET)
			buf := make([]byte, 128*1024*1024)
			for i := source_begin; i < source_end; i += 128 * 1024 * 1024 {
				newpos, _ := srcf.Seek(i, os.SEEK_SET)
				if newpos == i {
					rdl := i8(128 * 1024 * 1024)
					if source_end-i < 128*1024*1024 {
						rdl = source_end - i
					}
					rdn, rde := srcf.Read(buf[:rdl])
					if rde == nil {
						if i8(rdn) == rdl {
							tarf.Write(buf[:rdn])
						} else {
							E("read length error", rdn, "need", rdl)
						}
					} else {
						E("source read error", rde)
					}

				} else {
					E("seek source file error", newpos)
				}
			}
			tarf.Close()
			srcf.Close()
			fmt.Println("成功完成")
			return
		} else {
			fmt.Println("源文件打开失败", srcfe)
		}
		return
	case "ArrangeN", "an":
		an := sI(os.Args[2])
		data := os.Args[3]
		var datas []string
		if fie(data) {
			datas = fili(data)
			outf := newf(data + ".arrange")
			defer outf.Close()
			cur := make([]int, an)
			for {
				for ci, c := range cur {
					if ci < len(cur)-1 {
						outf.Write(U1(datas[c] + "\t"))
					} else {
						outf.Write(U1(datas[c]))
					}
				}
				outf.Write(U1("\n"))
				badded := false
				for n := len(cur) - 1; n >= 0; n -= 1 {
					if cur[n]+1 < len(datas) {
						cur[n] += 1
						badded = true
						break
					} else {
						if n-1 < 0 {
							break
						} else {
							cur[n] = 0
						}
					}
				}
				if badded == false {
					break
				}
			}
		} else {
			datas := regexp.MustCompile("[ \t\r\n,;]+").Split(data, -1)
			cur := make([]int, an)
			for {
				va := []uint8{}
				for ci, c := range cur {
					if ci < len(cur)-1 {
						va = append(va, U1(datas[c]+"\t")...)
					} else {
						va = append(va, U1(datas[c])...)
					}
				}
				fmt.Println(s(va))
				badded := false
				for n := len(cur) - 1; n >= 0; n -= 1 {
					if cur[n]+1 < len(datas) {
						cur[n] += 1
						badded = true
						break
					} else {
						if n-1 < 0 {
							break
						} else {
							cur[n] = 0
						}
					}
				}
				if badded == false {
					break
				}
			}
		}
		return
	case "CombineN", "cn":
		cn := sI(os.Args[2])
		data := os.Args[3]
		var datas []string
		if fie(data) {
			datas = fili(data)
			outf := newf(data + ".combine")
			defer outf.Close()
			cpdo[string](func(vals ...string) error {
				for vi, val := range vals {
					if vi < len(vals)-2 {
						outf.Write(U1(val + "\t"))
					} else {
						outf.Write(U1(val))
					}
				}
				return nil
			}, cn, datas...)
		} else {
			datas := regexp.MustCompile("[ \t\r\n,;~^/\\\\\\+]+").Split(data, -1)
			cpdo[string](func(vals ...string) error {
				lid := []byte{}
				for vi, val := range vals {
					if vi < len(vals)-2 {
						lid = append(lid, U1(val+"\t")...)
					} else {
						lid = append(lid, U1(val)...)
					}
				}
				fmt.Println(s(lid))
				return nil
			}, cn, datas...)
		}
		return
	case "TextLineIntersect", "tli":
		cm := make(map[string]bool)
		var tli []string
		if fie(os.Args[2]) {
			tli = fili(os.Args[2])
		} else {
			tli = rsr("[ \r\n\t,、，\\|/\\\\；～~•]+^│]+").Split(os.Args[2], -1)
		}
		for _, c := range tli {
			cm[c] = true
		}
		for _, text := range os.Args[3:] {
			var tl []string
			if fie(text) {
				tl = fili(text)
			} else {
				tl = rsr("[ \r\n\t,、，\\|/\\\\；～~•]+^│]+").Split(text, -1)
			}
			cm2 := make(map[string]bool)
			for _, c := range tl {
				cm2[c] = true
			}
			for c, _ := range cm {
				if cm2[c] == false {
					delete(cm, c)
				}
			}
		}
		cl := []string{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[string](scmp, cl)
		if fie(os.Args[2]) {
			outf := newf(os.Args[2] + "intersect")
			for _, c := range cl {
				outf.Write(U1(c + "\n"))
			}
			outf.Close()
		} else {
			for _, c := range cl {
				fmt.Println(c)
			}
		}
		return
	case "TextLineMerge", "tlm":
		cm := make(map[string]bool)
		for _, text := range os.Args[2:] {
			var tli []string
			if fie(text) {
				tli = fili(text)
			} else {
				tli = rsr("[ \r\n\t,、，\\|/\\\\；～~•]+^│]+").Split(text, -1)
			}
			for _, c := range tli {
				cm[c] = true
			}
		}
		cl := []string{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[string](scmp, cl)
		if fie(os.Args[2]) {
			outf := newf(os.Args[2] + ".merge")
			for _, c := range cl {
				outf.Write(U1(c + "\n"))
			}
			outf.Close()
		} else {
			for _, c := range cl {
				fmt.Println(c)
			}
		}
		return
	case "TextLineExclude", "tle":
		var srct []string
		if fie(os.Args[2]) {
			srct = fili(os.Args[2])
		} else {
			srct = rsr("[ \r\n\t,、，\\|/\\\\；～~•]+^│]+").Split(os.Args[2], -1)
		}
		var ext []string
		if fie(os.Args[3]) {
			ext = fili(os.Args[3])
		} else {
			ext = rsr("[ \r\n\t,、，\\|/\\\\；～~•]+^│]+").Split(os.Args[3], -1)
		}
		cm := make(map[string]bool)
		for _, c := range ext {
			cm[c] = true
		}
		cl := []string{}
		clm := make(map[string]bool)
		for _, c := range srct {
			if cm[c] == false {
				if clm[c] == false {
					clm[c] = true
					cl = append(cl, c)
				}
			}
		}
		qs[string](scmp, cl)
		if fie(os.Args[2]) {
			outf := newf(os.Args[2] + ".exclude")
			for _, c := range cl {
				outf.Write(U1(c + "\n"))
			}
			outf.Close()
		} else {
			for _, c := range cl {
				fmt.Println(c)
			}
		}
		return
	case "TextLineUnique", "tlu":
		cm := make(map[string]bool)
		var tl []string
		if fie(os.Args[2]) {
			tl = fili(os.Args[2])
		} else {
			tl = rsr("[ \r\n\t,、，\\|/\\\\；～~•]+^│]+").Split(os.Args[2], -1)
		}
		for _, c := range tl {
			cm[c] = true
		}
		cl := []string{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[string](scmp, cl)
		if fie(os.Args[2]) {
			outf := newf(os.Args[2] + ".unique")
			for _, c := range cl {
				outf.Write(U1(c + "\n"))
			}
			outf.Close()
		} else {
			for _, c := range cl {
				fmt.Println(c)
			}
		}
		return

	case "CharsetToRange", "cstr":
		text := os.Args[2]
		if fie(text) {
			text = s(fir(text))
		}
		us := []rune(text)
		um := make(map[rune]bool)
		for _, c := range us {
			um[c] = true
		}
		ul := []rune{}
		for c, _ := range um {
			ul = append(ul, c)
		}
		qs[int32](d4cmp, ul)
		rg := []rune{}
		start := rune(0)
		pre := rune(0)
		for _, c := range ul {
			if start == 0 {
				start = c
				pre = c
				continue
			}
			if c-pre == 1 {
				pre = c
				continue
			} else {
				if pre-start > 1 {
					rg = append(rg, start)
					rg = append(rg, '-')
					rg = append(rg, pre)
					start = c
					pre = c
					continue
				} else if pre-start == 1 {
					rg = append(rg, start)
					rg = append(rg, pre)
					start = c
					pre = c
					continue
				} else if pre-start == 0 {
					rg = append(rg, start)
					start = c
					pre = c
					continue
				}
			}
		}
		if pre-start > 1 {
			rg = append(rg, start)
			rg = append(rg, '-')
			rg = append(rg, pre)
		} else if pre-start == 1 {
			rg = append(rg, start)
			rg = append(rg, pre)
		} else if pre-start == 0 {
			rg = append(rg, start)
		}
		fmt.Println("字符集转范围结果:")
		fmt.Println(s(rg))
		return
	case "CharsetRange", "csr":
		lis := rss("[-]", os.Args[2])
		fmt.Println("lis", lis)
		if len(lis) == 2 {
			if len(lis[0]) > 0 && len(lis[1]) > 0 {
				rl := []rune{}
				if len(lis[0]) > 0 {
					start := i4(-1)
					end := i4(-1)
					if lis[0][0] == 'u' {
						start = hd4(lis[0][1:])
					} else {
						start = sd4(lis[0])
					}
					if lis[1][0] == 'u' {
						end = hd4(lis[1][1:])
					} else {
						end = sd4(lis[1])
					}
					for i := start; i <= end; i += 1 {
						rl = append(rl, i)
					}
					fmt.Println("字符集范围结果")
					fmt.Println(s(rl))
				} else {
					for i := []rune(lis[0])[0]; i <= []rune(lis[2])[0]; i += 1 {
						rl = append(rl, i)
					}
					fmt.Println("字符集范围结果")
					fmt.Println(s(rl))
				}
			} else if len(lis[1]) > 0 {
				if len(lis[1]) > 0 {
					rl := []rune{}
					start := []rune(lis[1])[0] - 100
					if start < 0 {
						start = 0
					}
					for i := start; i < []rune(lis[1])[0]; i += 1 {
						rl = append(rl, i)
					}
					fmt.Println("字符集范围结果")
					fmt.Println(s(rl))
				} else {
					E("格式错误, 字符集范围由'-'连接")
				}
			} else if len(lis[0]) > 0 {
				if len(lis[0]) > 0 {
					rl := []rune{}
					end := []rune(lis[0])[0] + 100
					for i := []rune(lis[0])[0]; i < end; i += 1 {
						rl = append(rl, i)
					}
					fmt.Println("字符集范围结果")
					fmt.Println(s(rl))
				} else {
					E("格式错误, 字符集范围由'-'连接")
				}
			} else {
				E("格式错误, 字符集范围由'-'连接")
			}
		} else {
			E("格式错误, 字符集范围由'-'连接")
		}
		return
	case "CharsetRegexString", "csrs":
		cm := make(map[rune]bool)
		text := os.Args[2]
		if fie(text) {
			text = s(fir(os.Args[2]))
		}
		for _, c := range []rune(text) {
			cm[c] = true
		}
		cl := []rune{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[int32](d4cmp, cl)
		res := []rune{}
		begc := int32(-1)
		prec := int32(-1)
		for _, c := range cl {
			if prec == -1 {
				begc = c
				prec = c
				continue
			}
			if c-prec == 1 {
				prec = c
				continue
			}
			if begc != -1 && prec != -1 && prec-begc >= 2 {
				res = append(res, begc)
				res = append(res, '-')
				res = append(res, prec)
				if si(s(res), "--") != -1 {
					E("begc", begc, "prec", prec)
				}
				begc = c
				prec = c
				continue
			} else if begc != -1 && prec != -1 && prec-begc == 1 {
				res = append(res, begc)
				res = append(res, prec)
				begc = c
				prec = c
				continue
			} else if begc != -1 && prec != -1 && prec-begc == 0 {
				res = append(res, begc)
				begc = c
				prec = c
				continue
			} else {
				panic("error")
			}
		}
		if begc != -1 && prec != -1 && prec-begc >= 2 {
			res = append(res, begc)
			res = append(res, '-')
			res = append(res, prec)
		} else if begc != -1 && prec != -1 && prec-begc == 1 {
			res = append(res, begc)
			res = append(res, prec)
		} else if begc != -1 && prec != -1 && prec-begc == 0 {
			res = append(res, begc)
		} else {
			panic("error")
		}
		fmt.Println("字符集转正则表达式字符串:")
		fmt.Println(s(res))
		return
	case "CharsetMiddleMiss", "csmm":
		cm := make(map[rune]bool)
		text := os.Args[2]
		if fie(text) {
			text = s(fir(os.Args[2]))
		}
		for _, c := range []rune(text) {
			cm[c] = true
		}
		cl := []rune{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[int32](d4cmp, cl)
		res := []rune{}
		begc := int32(-1)
		prec := int32(-1)
		for _, c := range cl {
			if prec == -1 {
				begc = c
				prec = c
				continue
			}
			if c-prec == 1 {
				prec = c
				continue
			}
			if begc != -1 && prec != -1 && prec-begc >= 2 {
				res = append(res, begc)
				res = append(res, '-')
				res = append(res, prec)
				if si(s(res), "--") != -1 {
					E("begc", begc, "prec", prec)
				}
				mmu := []rune{}
				for i := prec + 1; i < c; i += 1 {
					mmu = append(mmu, i)
				}
				if len(mmu) > 0 {
					res = append(res, '\n')
					res = append(res, '\t')
					res = append(res, mmu...)
					res = append(res, '\n')
				}
				begc = c
				prec = c
				continue
			} else if begc != -1 && prec != -1 && prec-begc == 1 {
				res = append(res, begc)
				res = append(res, prec)
				mmu := []rune{}
				for i := prec + 1; i < c; i += 1 {
					mmu = append(mmu, i)
				}
				if len(mmu) > 0 {
					res = append(res, '\n')
					res = append(res, '\t')
					res = append(res, mmu...)
					res = append(res, '\n')
				}
				begc = c
				prec = c
				continue
			} else if begc != -1 && prec != -1 && prec-begc == 0 {
				res = append(res, begc)
				mmu := []rune{}
				for i := prec + 1; i < c; i += 1 {
					mmu = append(mmu, i)
				}
				if len(mmu) > 0 {
					res = append(res, '\n')
					res = append(res, '\t')
					res = append(res, mmu...)
					res = append(res, '\n')
				}
				begc = c
				prec = c
				continue
			} else {
				panic("error")
			}
		}
		if begc != -1 && prec != -1 && prec-begc >= 2 {
			res = append(res, begc)
			res = append(res, '-')
			res = append(res, prec)
		} else if begc != -1 && prec != -1 && prec-begc == 1 {
			res = append(res, begc)
			res = append(res, prec)
		} else if begc != -1 && prec != -1 && prec-begc == 0 {
			res = append(res, begc)
		} else {
			panic("error")
		}
		fmt.Println("字符集中间丢失的字符串:")
		fmt.Println(s(res))
		return
	case "CharsetIntersect", "csi":
		cm := make(map[rune]bool)
		text := os.Args[2]
		if fie(text) {
			text = s(fir(text))
		}
		for _, c := range []rune(text) {
			cm[c] = true
		}
		for _, text := range os.Args[3:] {
			if fie(text) {
				text = s(fir(text))
			}
			cm2 := make(map[rune]bool)
			for _, c := range []rune(text) {
				cm2[c] = true
			}
			for c, _ := range cm {
				if cm2[c] == false {
					delete(cm, c)
				}
			}
		}
		cl := []rune{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[int32](d4cmp, cl)
		fmt.Println("字符交集结果:")
		fmt.Println(s(cl))
		return
	case "CharsetMerge", "csm":
		cm := make(map[rune]bool)
		for _, text := range os.Args[2:] {
			if fie(text) {
				text = s(fir(text))
			}
			for _, c := range []rune(text) {
				cm[c] = true
			}
		}
		cl := []rune{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[int32](d4cmp, cl)
		fmt.Println("字符合并结果:")
		fmt.Println(s(cl))
		return
	case "CharsetExclude", "cse":
		srct := os.Args[2]
		if fie(srct) {
			srct = s(fir(srct))
		}
		ext := os.Args[3]
		if fie(ext) {
			ext = s(fir(ext))
		}
		cm := make(map[rune]bool)
		for _, c := range []rune(ext) {
			cm[c] = true
		}
		cl := []rune{}
		clm := make(map[rune]bool)
		for _, c := range []rune(srct) {
			if cm[c] == false {
				if clm[c] == false {
					clm[c] = true
					cl = append(cl, c)
				}
			}
		}
		qs[int32](d4cmp, cl)
		fmt.Println("排除字符后结果:")
		fmt.Println(s(cl))
		return
	case "CharsetUnique", "csu":
		cm := make(map[rune]bool)
		text := os.Args[2]
		if fie(text) {
			text = s(fir(os.Args[2]))
		}
		for _, c := range []rune(text) {
			cm[c] = true
		}
		cl := []rune{}
		for c, _ := range cm {
			cl = append(cl, c)
		}
		qs[int32](d4cmp, cl)
		fmt.Println(s(cl))
		return
	case "dicttcmp":
		di1 := distd(os.Args[2])
		di2 := distd(os.Args[3])
		d1s, _ := os.ReadDir(di1)
		d2s, _ := os.ReadDir(di2)
		rl := []byte("文件名字相同内容不同文件\n")
		rl2 := []byte("在目录1中有2中没有的文件\n")
		rl3 := []byte("在目录2中有1中没有的文件\n")
		for _, d1 := range d1s {
			bfound := false
			for _, i2 := range d2s {
				if i2.Name() == d1.Name() {
					bfound = true
					ctt1, _ := ioutil.ReadFile(di1 + d1.Name())
					ctt2, _ := ioutil.ReadFile(di2 + i2.Name())
					if bytes.Index(ctt1, []byte{0}) == -1 && bytes.Index(ctt2, []byte{0}) == -1 {
						lis1 := regexp.MustCompile("[\r\n]+").Split(s(ctt1), -1)
						lis2 := regexp.MustCompile("[\r\n]+").Split(s(ctt2), -1)
						if len(lis1) != len(lis2) {
							rl = append(rl, U1(di1+d1.Name()+"\t"+di2+i2.Name()+"\n")...)
						} else {
							for lii, li := range lis1 {
								if lis2[lii] != li {
									rl = append(rl, U1(di1+d1.Name()+"\t"+di2+i2.Name()+"\n")...)
									break
								}
							}
						}
					} else {
						if bytes.Compare(ctt1, ctt2) != 0 {
							rl = append(rl, U1(di1+d1.Name()+"\t"+di2+i2.Name()+"\n")...)
						}
					}
				}
			}
			if bfound == false {
				rl2 = append(rl2, U1(di1+d1.Name()+"\n")...)
			}
		}
		for _, i2 := range d2s {
			bfound := false
			for _, d1 := range d1s {
				if i2.Name() == d1.Name() {
					bfound = true
				}
			}
			if bfound == false {
				rl3 = append(rl3, U1(di2+i2.Name()+"\n")...)
			}
		}
		rl = append(rl, rl2...)
		rl = append(rl, rl3...)
		fmt.Println(string(rl))
		return
	case "enxz":
		ctt := fir(os.Args[2])
		t1 := time.Now()
		enflatectt := enxz(ctt, nil)
		dpr("use naoseconds", time.Now().UnixNano()-t1.UnixNano())
		if len(os.Args) >= 4 {
			fiw(os.Args[3], enflatectt)
		} else {
			fiw(os.Args[2]+".xz", enflatectt)
		}
		pr("压缩前", len(ctt), "压缩后", len(enflatectt))
		return
	case "dexz":
		ctt := fir(os.Args[2])
		deflatectt := dexz(ctt, nil)
		if len(os.Args) >= 4 {
			fiw(os.Args[3], deflatectt)
		} else {
			fiw(os.Args[2]+".dexz", deflatectt)
		}
		pr("解压前", len(ctt), "解压后", len(deflatectt))
		return
	case "enflate":
		ctt := fir(os.Args[2])
		t1 := time.Now()
		enflatectt := enflate(ctt, 9, nil)
		dpr("use naoseconds", time.Now().UnixNano()-t1.UnixNano())
		if len(os.Args) >= 4 {
			fiw(os.Args[3], enflatectt)
		} else {
			fiw(os.Args[2]+".flate", enflatectt)
		}
		pr("压缩前", len(ctt), "压缩后", len(enflatectt))
		return
	case "deflate":
		ctt := fir(os.Args[2])
		deflatectt := deflate(ctt, nil)
		if len(os.Args) >= 4 {
			fiw(os.Args[3], deflatectt)
		} else {
			fiw(os.Args[2]+".deflate", deflatectt)
		}
		pr("解压前", len(ctt), "解压后", len(deflatectt))
		return
	case "FileLinesUnique", "flu":
		StringsSave(FileLinesUnique(os.Args[2]), os.Args[2]+".flu")
		return
	case "FileLinesStatItemCount", "flsic":
		icm := FileLinesStatItemCount(os.Args[2])
		lis := []string{}
		cntls := []int{}
		for k, v := range icm {
			lis = append(lis, k)
			cntls = append(cntls, v)
		}
		var tempk string
		qsn[int](Icmp, func(i int) {
			tempk = lis[i]
		}, func(set_lefti, set_righti int) {
			lis[set_lefti] = lis[set_righti]
		}, func(i int) {
			lis[i] = tempk
		}, cntls, 0, len(cntls)-1)
		ff := opennewf(os.Args[2] + ".flsic")
		for i := 0; i < len(lis); i += 1 {
			ff.Write(U1(lis[i] + "\t" + Is(cntls[i]) + "\n"))
		}
		ff.Close()
		return
	case "FileLinesSortUnique", "flsu":
		lis := FileLinesSortUnique(os.Args[2])
		fiw(os.Args[2]+".flrmr", sjoin(lis, "\b"))
		return
	case "FileLinesRegexMatchDeleteUnique", "flrmd":
		lis := FileLinesRegexMatchDeleteUnique(os.Args[2], os.Args[3])
		fiw(os.Args[2]+".flrmr", sjoin(lis, "\b"))
		return
	case "FileLinesRegexMatchReserveUnique", "flrmr":
		lis := FileLinesRegexMatchReserveUnique(os.Args[2], os.Args[3])
		fiw(os.Args[2]+".flrmr", sjoin(lis, "\b"))
		return
	case "FileIndentLinesTrimLineUnique", "filtlu":
		lis := FileIndentLinesTrimLineUnique(os.Args[2])
		ff := opennewf(os.Args[2] + ".filtlu")
		ff.Write(U1(sjoin(lis, "\n")))
		ff.Close()
		pr("成功输出到文件:", os.Args[2]+".filtlu")
		return
	case "help", "Help":
		if len(os.Args) == 2 {
			fmt.Println(help)
			return
		} else {
			filterregex := os.Args[2]
			re, ree := regexp.Compile("(?ism)" + filterregex)
			if ree != nil {
				pr("regex error", ree)
				return
			}
			helpls := ssp(help, "\n")
			for _, li := range helpls {
				if re.MatchString(li) {
					fmt.Println(li)
				}
			}
			return
		}
	case "ReplaceManyTimes", "rmt":
		ctt := fir(os.Args[2])
		repfdwith := []string{}
		var Find, Replace, Regex string
		if fie(os.Args[3]) {
			def := fir(os.Args[3])
			for i := 0; i < len(def); i += 1 {
				if i+len("Find=") < len(def) && bytes.Compare(def[i:i+len("Find=")], U1("Find=")) == 0 {
					i = i + len("Find=")
					j := i
					for ; j < len(def); j += 1 {
						for j < len(def) && def[j] != '\n' {
							j += 1
						}
						if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Rep")], U1("Rep")) == 0 || bytes.Compare(def[j+1:j+1+len("Fin")], U1("Fin")) == 0 || bytes.Compare(def[j+1:j+1+len("Reg")], U1("Reg")) == 0) {
							break
						}
					}
					Find = strs(s(def[i:j]))
					repfdwith = append(repfdwith, "sf:"+Find)
				} else if i+len("Replace=") < len(def) && bytes.Compare(def[i:i+len("Replace=")], U1("Replace=")) == 0 {
					i = i + len("Replace=")
					j := i
					for ; j < len(def); j += 1 {
						for j < len(def) && def[j] != '\n' {
							j += 1
						}
						if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Rep")], U1("Rep")) == 0 || bytes.Compare(def[j+1:j+1+len("Fin")], U1("Fin")) == 0 || bytes.Compare(def[j+1:j+1+len("Reg")], U1("Reg")) == 0) {
							break
						}
					}
					Replace = strs(s(def[i:j]))
					repfdwith = append(repfdwith, Replace)
				} else if i+len("Regex=") < len(def) && bytes.Compare(def[i:i+len("Regex=")], U1("Regex=")) == 0 {
					i = i + len("Regex=")
					j := i
					for ; j < len(def); j += 1 {
						for j < len(def) && def[j] != '\n' {
							j += 1
						}
						if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Rep")], U1("Rep")) == 0 || bytes.Compare(def[j+1:j+1+len("Fin")], U1("Fin")) == 0 || bytes.Compare(def[j+1:j+1+len("Reg")], U1("Reg")) == 0) {
							break
						}
					}
					Regex = strs(s(def[i:j]))
					repfdwith = append(repfdwith, "rxf:"+Regex)
				} else {
					for i < len(def) && def[i] != '\n' {
						i += 1
					}
				}
			}
		}
		for i := 0; i < len(repfdwith); i += 2 {
			if spre(repfdwith[i], "sf:") {
				repfdwith[i] = strs(repfdwith[i][3:])
				pr("[Find]", repfdwith[i], "[Replace]", repfdwith[i+1])
				ctt = bytes.Replace(ctt, U1(repfdwith[i]), U1(repfdwith[i+1]), -1)
			} else if spre(repfdwith[i], "rxf:") {
				repfdwith[i] = strs(repfdwith[i][4:])
				pr("[Regex]", repfdwith[i], "[Replace]", repfdwith[i+1])
				ctt = zrex(ctt, repfdwith[i], repfdwith[i+1], -1)
			}
		}
		fiw(os.Args[2]+".reprl", ctt)
		pr("完成")
		return
	case "GenerateGoBaseTypeDoFunc", "ggbtdf":
		var ErrRet string
		var BasesBasesRet, BasesBaseRet, BaseBaseRet, BaseBasesRet, BaseNilRet, BasesNilRet, NilBaseRet, NilBasesRet, NilNilRet string
		if len(os.Args) >= 4 {
			BaseBaseRet = os.Args[3]
		}
		for i := 0; i < len(os.Args); i += 1 {
			pr("os.Args[i]", os.Args[i])
			if spre(os.Args[i], "BasesBasesRet=") {
				BasesBasesRet = os.Args[i][len("BasesBasesRet="):]
				BasesBasesRet = strings.ReplaceAll(BasesBasesRet, "\\n", "\n")
				BasesBasesRet = strings.ReplaceAll(BasesBasesRet, "\\t", "\t")
			} else if spre(os.Args[i], "BasesBaseRet=") {
				BasesBaseRet = os.Args[i][len("BasesBaseRet="):]
				BasesBaseRet = strings.ReplaceAll(BasesBaseRet, "\\n", "\n")
				BasesBaseRet = strings.ReplaceAll(BasesBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseBaseRet=") {
				BaseBaseRet = os.Args[i][len("BaseBaseRet="):]
				BaseBaseRet = strings.ReplaceAll(BaseBaseRet, "\\n", "\n")
				BaseBaseRet = strings.ReplaceAll(BaseBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseBasesRet=") {
				BaseBasesRet = os.Args[i][len("BaseBasesRet="):]
				BaseBasesRet = strings.ReplaceAll(BaseBasesRet, "\\n", "\n")
				BaseBasesRet = strings.ReplaceAll(BaseBasesRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseNilRet=") {
				BaseNilRet = os.Args[i][len("BaseNilRet="):]
				BaseNilRet = strings.ReplaceAll(BaseNilRet, "\\n", "\n")
				BaseNilRet = strings.ReplaceAll(BaseNilRet, "\\t", "\t")
			} else if spre(os.Args[i], "NilBaseRet=") {
				NilBaseRet = os.Args[i][len("NilBaseRet="):]
				NilBaseRet = strings.ReplaceAll(NilBaseRet, "\\n", "\n")
				NilBaseRet = strings.ReplaceAll(NilBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "NilNilRet=") {
				NilNilRet = os.Args[i][len("NilNilRet="):]
				NilNilRet = strings.ReplaceAll(NilNilRet, "\\n", "\n")
				NilNilRet = strings.ReplaceAll(NilNilRet, "\\t", "\t")
			} else if spre(os.Args[i], "ErrRet=") {
				ErrRet = os.Args[i][len("ErrRet="):]
				ErrRet = strings.ReplaceAll(ErrRet, "\\n", "\n")
				ErrRet = strings.ReplaceAll(ErrRet, "\\t", "\t")
			} else if fie(os.Args[i]) {
				def := fir(os.Args[i])
				for i := 0; i < len(def); i += 1 {
					if i+len("BasesBasesRet=") < len(def) && bytes.Compare(def[i:i+len("BasesBasesRet=")], U1("BasesBasesRet=")) == 0 {
						i = i + len("BasesBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesBasesRet = strs(s(def[i:j]))
					} else if i+len("BasesBaseRet=") < len(def) && bytes.Compare(def[i:i+len("BasesBaseRet=")], U1("BasesBaseRet=")) == 0 {
						i = i + len("BasesBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesBaseRet = strs(s(def[i:j]))
					} else if i+len("BaseBaseRet=") < len(def) && bytes.Compare(def[i:i+len("BaseBaseRet=")], U1("BaseBaseRet=")) == 0 {
						i = i + len("BaseBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseBaseRet = strs(s(def[i:j]))
					} else if i+len("BaseBasesRet=") < len(def) && bytes.Compare(def[i:i+len("BaseBasesRet=")], U1("BaseBasesRet=")) == 0 {
						i = i + len("BaseBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseBasesRet = strs(s(def[i:j]))
					} else if i+len("BaseNilRet=") < len(def) && bytes.Compare(def[i:i+len("BaseNilRet=")], U1("BaseNilRet=")) == 0 {
						i = i + len("BaseNilRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseNilRet = strs(s(def[i:j]))
					} else if i+len("BasesNilRet=") < len(def) && bytes.Compare(def[i:i+len("BasesNilRet=")], U1("BasesNilRet=")) == 0 {
						i = i + len("BasesNilRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesNilRet = strs(s(def[i:j]))
					} else if i+len("NilBaseRet=") < len(def) && bytes.Compare(def[i:i+len("NilBaseRet=")], U1("NilBaseRet=")) == 0 {
						i = i + len("NilBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						NilBaseRet = strs(s(def[i:j]))
					} else if i+len("NilBasesRet=") < len(def) && bytes.Compare(def[i:i+len("NilBasesRet=")], U1("NilBasesRet=")) == 0 {
						i = i + len("NilBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						NilBasesRet = strs(s(def[i:j]))
					} else if i+len("NilNilRet=") < len(def) && bytes.Compare(def[i:i+len("NilNilRet=")], U1("NilNilRet=")) == 0 {
						i = i + len("NilNilRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						NilNilRet = strs(s(def[i:j]))
					} else {
						for i < len(def) && def[i] != '\n' {
							i += 1
						}
					}
				}
			}
		}
		pr(">BasesBasesRet", BasesBasesRet)
		pr(">BasesBaseRet", BasesBaseRet)
		pr(">BaseBaseRet", BaseBaseRet)
		pr(">BaseBasesRet", BaseBasesRet)
		pr(">BaseNilRet", BaseNilRet)
		pr(">BasesNilRet", BasesNilRet)
		pr(">NilBaseRet", NilBaseRet)
		pr(">NilBasesRet", NilBasesRet)
		pr(">NilNilRet", NilNilRet)
		pr(">ErrRet", ErrRet)

		ts := strings.Split(str(os.Args[2], " \t|\r\n"), "|")
		tpl := func(a string) string {
			if spre(a, "[]") {
				return a
			} else {
				return "[]" + a
			}
		}
		baispl := func(a string) bool {
			if spre(a, "[]") {
				return true
			}
			return false
		}
		tma := func(tys ...string) string {
			nums := []int{}
			for _, ty := range tys {
				nz := []byte{}
				for i := 0; i < len(ty); i += 1 {
					if uuisd(ty[i]) {
						nz = append(nz, ty[i])
					}
				}
				nums = append(nums, sI(s(nz)))
			}
			sort.Ints(nums)
			for _, ty := range tys {
				if strings.Index(ty, Is(nums[len(nums)-1])) != -1 {
					return strl(ty, "[]")
				}
			}
			return strl(tys[0], "[]")
		}
		tmas := func(tys ...string) string {
			nums := []int{}
			for _, ty := range tys {
				nz := []byte{}
				for i := 0; i < len(ty); i += 1 {
					if uuisd(ty[i]) {
						nz = append(nz, ty[i])
					}
				}
				nums = append(nums, sI(s(nz)))
			}
			sort.Ints(nums)
			for _, ty := range tys {
				if strings.Index(ty, Is(nums[len(nums)-1])) != -1 {
					if spre(ty, "[]") {
						return ty
					} else {
						return "[]" + ty
					}
				}
			}
			if spre(tys[0], "[]") {
				return tys[0]
			} else {
				return "[]" + tys[0]
			}
		}
		funccode := []byte{}
		funccode = append(funccode, U1(res("\t", 0)+"func GeneratedFunc(left,right any) (out any) {\n")...)
		funccode = append(funccode, U1(res("\t", 1)+"switch ba1:=left.(type) {\n")...)
		for _, tn1 := range ts {
			funccode = append(funccode, U1(res("\t", 1)+"case "+tn1+":\n")...)
			funccode = append(funccode, U1(res("\t", 2)+"switch ba2:=right.(type) {\n")...)
			for _, tn2 := range ts {
				funccode = append(funccode, U1(res("\t", 2)+"case "+tn2+":\n")...)
				var ret string
				if baispl(tn1) && baispl(tn2) {
					ret = res("\t", 3) + strings.ReplaceAll(BasesBasesRet, "TypeMaxs", tmas(tn1, tn2)) + "\n"
					ret = strings.ReplaceAll(ret, "TypeMax", tma(tn1, tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tn1)), "Base2s", tpl(tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tn1), "Base2", tn2)
					ret = strings.ReplaceAll(ret, "Type1", tn1)
					ret = strings.ReplaceAll(ret, "Type2", tn2)
				} else if baispl(tn1) && baispl(tn2) == false {
					ret = res("\t", 3) + strings.ReplaceAll(BasesBaseRet, "TypeMaxs", tmas(tn1, tn2)) + "\n"
					ret = strings.ReplaceAll(ret, "TypeMax", tma(tn1, tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tn1)), "Base2s", tpl(tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tn1), "Base2", tn2)
					ret = strings.ReplaceAll(ret, "Type1", tn1)
					ret = strings.ReplaceAll(ret, "Type2", tn2)
				} else if baispl(tn1) == false && baispl(tn2) == false {
					ret = res("\t", 3) + strings.ReplaceAll(BaseBaseRet, "TypeMaxs", tmas(tn1, tn2)) + "\n"
					ret = strings.ReplaceAll(ret, "TypeMax", tma(tn1, tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tn1)), "Base2s", tpl(tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tn1), "Base2", tn2)
					ret = strings.ReplaceAll(ret, "Type1", tn1)
					ret = strings.ReplaceAll(ret, "Type2", tn2)
				} else if baispl(tn1) == false && baispl(tn2) {
					ret = res("\t", 3) + strings.ReplaceAll(BaseBasesRet, "TypeMaxs", tmas(tn1, tn2)) + "\n"
					ret = strings.ReplaceAll(ret, "TypeMax", tma(tn1, tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tn1)), "Base2s", tpl(tn2))
					ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tn1), "Base2", tn2)
					ret = strings.ReplaceAll(ret, "Type1", tn1)
					ret = strings.ReplaceAll(ret, "Type2", tn2)
				}
				retls := ssp(strs(ret), "\n")
				delta := 0
				for _, rli := range retls {
					rli = strs(rli)
					if len(rli) > 0 && rli[0] == '}' {
						delta -= 1
					}
					funccode = append(funccode, U1(res("\t", 5+delta))...)
					funccode = append(funccode, U1(rli)...)
					if len(rli) > 0 && rli[len(rli)-1] == '{' {
						delta += 1
					}
					funccode = append(funccode, '\n')
				}
			}
			if BaseNilRet != "" {
				funccode = append(funccode, U1(res("\t", 2)+"case nil:\n")...)
				var ret string
				if baispl(tn1) {
					ret = res("\t", 3) + strings.ReplaceAll(BasesNilRet, "Base1s", tpl(tn1)) + "\n"
					ret = strings.ReplaceAll(BaseNilRet, "Base1", tn1)
					ret = strings.ReplaceAll(BaseNilRet, "Type1", tn1)
					ret = strings.ReplaceAll(BaseNilRet, "Type2", "nil")
				} else {
					ret = res("\t", 3) + strings.ReplaceAll(BasesNilRet, "Base1s", tpl(tn1)) + "\n"
					ret = strings.ReplaceAll(BaseNilRet, "Base1", tn1)
					ret = strings.ReplaceAll(BaseNilRet, "Type1", tn1)
					ret = strings.ReplaceAll(BaseNilRet, "Type2", "nil")
				}
				retls := ssp(strs(ret), "\n")
				delta := 0
				for _, rli := range retls {
					rli = strs(rli)
					if len(rli) > 0 && rli[0] == '}' {
						delta -= 1
					}
					funccode = append(funccode, U1(res("\t", 3+delta))...)
					funccode = append(funccode, U1(rli)...)
					if len(rli) > 0 && rli[len(rli)-1] == '{' {
						delta += 1
					}
				}
			}
			funccode = append(funccode, U1(res("\t", 2)+"default:\n")...)
			funccode = append(funccode, U1(res("\t", 3)+ErrRet+"\n")...)
			funccode = append(funccode, U1(res("\t", 2)+"}\n")...)
		}
		if NilBasesRet != "" || NilBaseRet != "" {
			funccode = append(funccode, U1(res("\t", 1)+"case nil:\n")...)
			funccode = append(funccode, U1(res("\t", 2)+"switch ba2:=right.(type) {\n")...)
			for _, tn2 := range ts {
				funccode = append(funccode, U1(res("\t", 2)+"case "+tn2+":\n")...)
				var ret string
				if baispl(tn2) {
					ret = res("\t", 5) + strings.ReplaceAll(NilBasesRet, "Type2", tn2)
				} else {
					ret = res("\t", 5) + strings.ReplaceAll(NilBaseRet, "Type2", tn2)
				}
				retls := ssp(strs(ret), "\n")
				delta := 0
				for _, rli := range retls {
					rli = strs(rli)
					if len(rli) > 0 && rli[0] == '}' {
						delta -= 1
					}
					funccode = append(funccode, U1(res("\t", 5+delta))...)
					funccode = append(funccode, U1(rli)...)
					if len(rli) > 0 && rli[len(rli)-1] == '{' {
						delta += 1
					}
					funccode = append(funccode, '\n')
				}
			}
		}
		funccode = append(funccode, U1(res("\t", 1)+"default:\n")...)
		funccode = append(funccode, U1(res("\t", 2)+ErrRet+"\n")...)
		funccode = append(funccode, U1(res("\t", 1)+"}\n")...)
		funccode = append(funccode, U1(res("\t", 1)+"return nil\n")...)
		funccode = append(funccode, U1(res("\t", 0)+"}\n")...)
		pr(s(funccode))
		return
	case "GenerateGoBaseObjectTypeDoFunc", "ggbotdf":
		var ErrRet string
		if len(os.Args) >= 5 {
			ErrRet = os.Args[4]
		}
		var objpre, ObjsObjsRet, ObjsObjRet, ObjObjRet, ObjObjsRet, ObjsBasesRet, ObjsBaseRet, ObjBaseRet, ObjBasesRet, BasesObjsRet, BasesObjRet, BaseObjRet, BaseObjsRet, BasesBasesRet, BasesBaseRet, BaseBaseRet, BaseBasesRet, ObjNilRet, BaseNilRet, NilObjRet, NilBaseRet, NilNilRet string
		BaseBaseRet = os.Args[3]
		if len(os.Args) >= 6 {
			objpre = os.Args[5]
		}
		for i := 0; i < len(os.Args); i += 1 {
			if spre(os.Args[i], "ObjsBasesRet=") {
				ObjsBasesRet = os.Args[i][len("ObjsBasesRet="):]
				ObjsBasesRet = strings.ReplaceAll(ObjsBasesRet, "\\n", "\n")
				ObjsBasesRet = strings.ReplaceAll(ObjsBasesRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjsBaseRet=") {
				ObjsBaseRet = os.Args[i][len("ObjsBaseRet="):]
				ObjsBaseRet = strings.ReplaceAll(ObjsBaseRet, "\\n", "\n")
				ObjsBaseRet = strings.ReplaceAll(ObjsBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjBaseRet=") {
				ObjBaseRet = os.Args[i][len("ObjBaseRet="):]
				ObjBaseRet = strings.ReplaceAll(ObjBaseRet, "\\n", "\n")
				ObjBaseRet = strings.ReplaceAll(ObjBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjBasesRet=") {
				ObjBasesRet = os.Args[i][len("ObjBasesRet="):]
				ObjBasesRet = strings.ReplaceAll(ObjBasesRet, "\\n", "\n")
				ObjBasesRet = strings.ReplaceAll(ObjBasesRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjsObjsRet=") {
				ObjsObjsRet = os.Args[i][len("ObjsObjsRet="):]
				ObjsObjsRet = strings.ReplaceAll(ObjsObjsRet, "\\n", "\n")
				ObjsObjsRet = strings.ReplaceAll(ObjsObjsRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjsObjRet=") {
				ObjsObjRet = os.Args[i][len("ObjsObjRet="):]
				ObjsObjRet = strings.ReplaceAll(ObjsObjRet, "\\n", "\n")
				ObjsObjRet = strings.ReplaceAll(ObjsObjRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjObjRet=") {
				ObjObjRet = os.Args[i][len("ObjObjRet="):]
				ObjObjRet = strings.ReplaceAll(ObjObjRet, "\\n", "\n")
				ObjObjRet = strings.ReplaceAll(ObjObjRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjObjsRet=") {
				ObjObjsRet = os.Args[i][len("ObjObjsRet="):]
				ObjObjsRet = strings.ReplaceAll(ObjObjsRet, "\\n", "\n")
				ObjObjsRet = strings.ReplaceAll(ObjObjsRet, "\\t", "\t")
			} else if spre(os.Args[i], "BasesObjsRet=") {
				BasesObjsRet = os.Args[i][len("BasesObjsRet="):]
				BasesObjsRet = strings.ReplaceAll(BasesObjsRet, "\\n", "\n")
				BasesObjsRet = strings.ReplaceAll(BasesObjsRet, "\\t", "\t")
			} else if spre(os.Args[i], "BasesObjRet=") {
				BasesObjRet = os.Args[i][len("BasesObjRet="):]
				BasesObjRet = strings.ReplaceAll(BasesObjRet, "\\n", "\n")
				BasesObjRet = strings.ReplaceAll(BasesObjRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseObjRet=") {
				BaseObjRet = os.Args[i][len("BaseObjRet="):]
				BaseObjRet = strings.ReplaceAll(BaseObjRet, "\\n", "\n")
				BaseObjRet = strings.ReplaceAll(BaseObjRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseObjsRet=") {
				BaseObjsRet = os.Args[i][len("BaseObjsRet="):]
				BaseObjsRet = strings.ReplaceAll(BaseObjsRet, "\\n", "\n")
				BaseObjsRet = strings.ReplaceAll(BaseObjsRet, "\\t", "\t")
			} else if spre(os.Args[i], "BasesBasesRet=") {
				BasesBasesRet = os.Args[i][len("BasesBasesRet="):]
				BasesBasesRet = strings.ReplaceAll(BasesBasesRet, "\\n", "\n")
				BasesBasesRet = strings.ReplaceAll(BasesBasesRet, "\\t", "\t")
			} else if spre(os.Args[i], "BasesBaseRet=") {
				BasesBaseRet = os.Args[i][len("BasesBaseRet="):]
				BasesBaseRet = strings.ReplaceAll(BasesBaseRet, "\\n", "\n")
				BasesBaseRet = strings.ReplaceAll(BasesBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseBaseRet=") {
				BaseBaseRet = os.Args[i][len("BaseBaseRet="):]
				BaseBaseRet = strings.ReplaceAll(BaseBaseRet, "\\n", "\n")
				BaseBaseRet = strings.ReplaceAll(BaseBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseBasesRet=") {
				BaseBasesRet = os.Args[i][len("BaseBasesRet="):]
				BaseBasesRet = strings.ReplaceAll(BaseBasesRet, "\\n", "\n")
				BaseBasesRet = strings.ReplaceAll(BaseBasesRet, "\\t", "\t")
			} else if spre(os.Args[i], "ObjNilRet=") {
				ObjNilRet = os.Args[i][len("ObjNilRet="):]
				ObjNilRet = strings.ReplaceAll(ObjNilRet, "\\n", "\n")
				ObjNilRet = strings.ReplaceAll(ObjNilRet, "\\t", "\t")
			} else if spre(os.Args[i], "BaseNilRet=") {
				BaseNilRet = os.Args[i][len("BaseNilRet="):]
				BaseNilRet = strings.ReplaceAll(BaseNilRet, "\\n", "\n")
				BaseNilRet = strings.ReplaceAll(BaseNilRet, "\\t", "\t")
			} else if spre(os.Args[i], "NilObjRet=") {
				NilObjRet = os.Args[i][len("NilObjRet="):]
				NilObjRet = strings.ReplaceAll(NilObjRet, "\\n", "\n")
				NilObjRet = strings.ReplaceAll(NilObjRet, "\\t", "\t")
			} else if spre(os.Args[i], "NilBaseRet=") {
				NilBaseRet = os.Args[i][len("NilBaseRet="):]
				NilBaseRet = strings.ReplaceAll(NilBaseRet, "\\n", "\n")
				NilBaseRet = strings.ReplaceAll(NilBaseRet, "\\t", "\t")
			} else if spre(os.Args[i], "NilNilRet=") {
				NilNilRet = os.Args[i][len("NilNilRet="):]
				NilNilRet = strings.ReplaceAll(NilNilRet, "\\n", "\n")
				NilNilRet = strings.ReplaceAll(NilNilRet, "\\t", "\t")
			} else if spre(os.Args[i], "ErrRet=") {
				ErrRet = os.Args[i][len("ErrRet="):]
				ErrRet = strings.ReplaceAll(ErrRet, "\\n", "\n")
				ErrRet = strings.ReplaceAll(ErrRet, "\\t", "\t")
			} else if fie(os.Args[i]) {
				def := fir(os.Args[i])
				for i := 0; i < len(def); i += 1 {
					if i+len("ObjsBasesRet=") < len(def) && bytes.Compare(def[i:i+len("ObjsBasesRet=")], U1("ObjsBasesRet=")) == 0 {
						i = i + len("ObjsBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjsBasesRet = strs(s(def[i:j]))
					} else if i+len("ObjsBaseRet=") < len(def) && bytes.Compare(def[i:i+len("ObjsBaseRet=")], U1("ObjsBaseRet=")) == 0 {
						i = i + len("ObjsBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjsBaseRet = strs(s(def[i:j]))
					} else if i+len("ObjBaseRet=") < len(def) && bytes.Compare(def[i:i+len("ObjBaseRet=")], U1("ObjBaseRet=")) == 0 {
						i = i + len("ObjBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjBaseRet = strs(s(def[i:j]))
					} else if i+len("ObjBasesRet=") < len(def) && bytes.Compare(def[i:i+len("ObjBasesRet=")], U1("ObjBasesRet=")) == 0 {
						i = i + len("ObjBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjBasesRet = strs(s(def[i:j]))
					} else if i+len("ObjsObjsRet=") < len(def) && bytes.Compare(def[i:i+len("ObjsObjsRet=")], U1("ObjsObjsRet=")) == 0 {
						i = i + len("ObjsObjsRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjsObjsRet = strs(s(def[i:j]))
					} else if i+len("ObjsObjRet=") < len(def) && bytes.Compare(def[i:i+len("ObjsObjRet=")], U1("ObjsObjRet=")) == 0 {
						i = i + len("ObjsObjRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjsObjRet = strs(s(def[i:j]))
					} else if i+len("ObjObjRet=") < len(def) && bytes.Compare(def[i:i+len("ObjObjRet=")], U1("ObjObjRet=")) == 0 {
						i = i + len("ObjObjRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjObjRet = strs(s(def[i:j]))
					} else if i+len("ObjObjsRet=") < len(def) && bytes.Compare(def[i:i+len("ObjObjsRet=")], U1("ObjObjsRet=")) == 0 {
						i = i + len("ObjObjsRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjObjsRet = strs(s(def[i:j]))
					} else if i+len("BasesObjsRet=") < len(def) && bytes.Compare(def[i:i+len("BasesObjsRet=")], U1("BasesObjsRet=")) == 0 {
						i = i + len("BasesObjsRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesObjsRet = strs(s(def[i:j]))
					} else if i+len("BasesObjRet=") < len(def) && bytes.Compare(def[i:i+len("BasesObjRet=")], U1("BasesObjRet=")) == 0 {
						i = i + len("BasesObjRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesObjRet = strs(s(def[i:j]))
					} else if i+len("BaseObjRet=") < len(def) && bytes.Compare(def[i:i+len("BaseObjRet=")], U1("BaseObjRet=")) == 0 {
						i = i + len("BaseObjRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseObjRet = strs(s(def[i:j]))
					} else if i+len("BaseObjsRet=") < len(def) && bytes.Compare(def[i:i+len("BaseObjsRet=")], U1("BaseObjsRet=")) == 0 {
						i = i + len("BaseObjsRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseObjsRet = strs(s(def[i:j]))
					} else if i+len("BasesBasesRet=") < len(def) && bytes.Compare(def[i:i+len("BasesBasesRet=")], U1("BasesBasesRet=")) == 0 {
						i = i + len("BasesBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesBasesRet = strs(s(def[i:j]))
					} else if i+len("BasesBaseRet=") < len(def) && bytes.Compare(def[i:i+len("BasesBaseRet=")], U1("BasesBaseRet=")) == 0 {
						i = i + len("BasesBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BasesBaseRet = strs(s(def[i:j]))
					} else if i+len("BaseBaseRet=") < len(def) && bytes.Compare(def[i:i+len("BaseBaseRet=")], U1("BaseBaseRet=")) == 0 {
						i = i + len("BaseBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseBaseRet = strs(s(def[i:j]))
					} else if i+len("BaseBasesRet=") < len(def) && bytes.Compare(def[i:i+len("BaseBasesRet=")], U1("BaseBasesRet=")) == 0 {
						i = i + len("BaseBasesRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseBasesRet = strs(s(def[i:j]))
					} else if i+len("ObjNilRet=") < len(def) && bytes.Compare(def[i:i+len("ObjNilRet=")], U1("ObjNilRet=")) == 0 {
						i = i + len("ObjNilRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ObjNilRet = strs(s(def[i:j]))
					} else if i+len("BaseNilRet=") < len(def) && bytes.Compare(def[i:i+len("BaseNilRet=")], U1("BaseNilRet=")) == 0 {
						i = i + len("BaseNilRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						BaseNilRet = strs(s(def[i:j]))
					} else if i+len("NilObjRet=") < len(def) && bytes.Compare(def[i:i+len("NilObjRet=")], U1("NilObjRet=")) == 0 {
						i = i + len("NilObjRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						NilObjRet = strs(s(def[i:j]))
					} else if i+len("NilBaseRet=") < len(def) && bytes.Compare(def[i:i+len("NilBaseRet=")], U1("NilBaseRet=")) == 0 {
						i = i + len("NilBaseRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						NilBaseRet = strs(s(def[i:j]))
					} else if i+len("NilNilRet=") < len(def) && bytes.Compare(def[i:i+len("NilNilRet=")], U1("NilNilRet=")) == 0 {
						i = i + len("NilNilRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						NilNilRet = strs(s(def[i:j]))
					} else if i+len("ErrRet=") < len(def) && bytes.Compare(def[i:i+len("ErrRet=")], U1("ErrRet=")) == 0 {
						i = i + len("ErrRet=")
						j := i
						for ; j < len(def); j += 1 {
							for j < len(def) && def[j] != '\n' {
								j += 1
							}
							if j+4 < len(def) && (bytes.Compare(def[j+1:j+1+len("Obj")], U1("Obj")) == 0 || bytes.Compare(def[j+1:j+1+len("Bas")], U1("Bas")) == 0 || bytes.Compare(def[j+1:j+1+len("Nil")], U1("Nil")) == 0 || bytes.Compare(def[j+1:j+1+len("Err")], U1("Err")) == 0) {
								break
							}
						}
						ErrRet = strs(s(def[i:j]))
					} else {
						for i < len(def) && def[i] != '\n' {
							i += 1
						}
					}
				}
			}
		}
		pr(">ObjsObjsRet", ObjsObjsRet)
		pr(">ObjsObjRet", ObjsObjRet)
		pr(">ObjObjRet", ObjObjRet)
		pr(">ObjObjsRet", ObjObjsRet)
		pr(">ObjsBasesRet", ObjsBasesRet)
		pr(">ObjsBaseRet", ObjsBaseRet)
		pr(">ObjBaseRet", ObjBaseRet)
		pr(">ObjBasesRet", ObjBasesRet)
		pr(">BasesObjsRet", BasesObjsRet)
		pr(">BasesObjRet", BasesObjRet)
		pr(">BaseObjRet", BaseObjRet)
		pr(">BaseObjsRet", BaseObjsRet)
		pr(">BasesBasesRet", BasesBasesRet)
		pr(">BasesBaseRet", BasesBaseRet)
		pr(">BaseBaseRet", BaseBaseRet)
		pr(">BaseBasesRet", BaseBasesRet)
		pr(">ObjNilRet", ObjNilRet)
		pr(">BaseNilRet", BaseNilRet)
		pr(">NilObjRet", NilObjRet)
		pr(">NilBaseRet", NilBaseRet)
		pr(">NilNilRet", NilNilRet)
		pr(">ErrRet", ErrRet)

		ts := strings.Split(os.Args[2], "|")
		ts1 := []s{}
		ts2 := []s{}
		for _, tna := range ts {
			if objpre != "" && spre(tna, objpre) {
				ts2 = append(ts2, tna)
			} else {
				ts1 = append(ts1, tna)
			}
		}
		ts2 = append(ts2, "nil")
		ts1 = append(ts1, "nil")
		funccode := []byte{}
		funccode = append(funccode, U1(res("\t", 0)+"func GenerateFunc(left,right any) (out any) {\n")...)
		funccode = append(funccode, U1(res("\t", 1)+"switch obj1:=left.(type) {\n")...)
		tpl := func(a string) string {
			if spre(a, "[]") {
				return a
			} else {
				return "[]" + a
			}
		}
		objispl := func(a string) bool {
			a = strr(a, " \t[]")
			if strings.HasSuffix(a, "s") {
				return true
			}
			return false
		}
		baispl := func(a string) bool {
			if spre(a, "[]") {
				return true
			}
			return false
		}
		tma := func(tys ...string) string {
			nums := []int{}
			for _, ty := range tys {
				nz := []byte{}
				for i := 0; i < len(ty); i += 1 {
					if uuisd(ty[i]) {
						nz = append(nz, ty[i])
					}
				}
				nums = append(nums, sI(s(nz)))
			}
			sort.Ints(nums)
			for _, ty := range tys {
				if strings.Index(ty, Is(nums[len(nums)-1])) != -1 {
					return strl(ty, "[]")
				}
			}
			return strl(tys[0], "[]")
		}
		tmas := func(tys ...string) string {
			nums := []int{}
			for _, ty := range tys {
				nz := []byte{}
				for i := 0; i < len(ty); i += 1 {
					if uuisd(ty[i]) {
						nz = append(nz, ty[i])
					}
				}
				nums = append(nums, sI(s(nz)))
			}
			sort.Ints(nums)
			for _, ty := range tys {
				if strings.Index(ty, Is(nums[len(nums)-1])) != -1 {
					if spre(ty, "[]") {
						return ty
					} else {
						return "[]" + ty
					}
				}
			}
			if spre(tys[0], "[]") {
				return tys[0]
			} else {
				return "[]" + tys[0]
			}
		}
		for _, tna2 := range ts2 {
			if tna2 != "nil" {
				funccode = append(funccode, U1(res("\t", 1)+"case "+tna2+":\n")...)
				funccode = append(funccode, U1(res("\t", 2)+"switch obj2:=right.(type) {\n")...)
				for _, tna22 := range ts2 {
					if tna22 != "nil" {
						funccode = append(funccode, U1(res("\t", 2)+"case "+tna22+":\n")...)
						var ret string
						if objispl(tna2) && objispl(tna22) {
							ret = res("\t", 3) + strings.ReplaceAll(ObjsObjsRet, "TypeMaxs", tmas(tna2, tna22)) + "\n"
							ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Obj2s", tpl(tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Obj2", tna22)
							ret = strings.ReplaceAll(ret, "Type1", tna2)
							ret = strings.ReplaceAll(ret, "Type2", tna22)
						} else if objispl(tna2) && objispl(tna22) == false {
							ret = res("\t", 3) + strings.ReplaceAll(ObjsObjRet, "TypeMaxs", tmas(tna2, tna22)) + "\n"
							ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Obj2s", tpl(tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Obj2", tna22)
							ret = strings.ReplaceAll(ret, "Type1", tna2)
							ret = strings.ReplaceAll(ret, "Type2", tna22)
						} else if objispl(tna2) == false && objispl(tna22) == false {
							ret = res("\t", 3) + strings.ReplaceAll(ObjObjRet, "TypeMaxs", tmas(tna2, tna22)) + "\n"
							ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Obj2s", tpl(tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Obj2", tna22)
							ret = strings.ReplaceAll(ret, "Type1", tna2)
							ret = strings.ReplaceAll(ret, "Type2", tna22)
						} else if objispl(tna2) == false && objispl(tna22) {
							ret = res("\t", 3) + strings.ReplaceAll(ObjObjsRet, "TypeMaxs", tmas(tna2, tna22)) + "\n"
							ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Obj2s", tpl(tna22))
							ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Obj2", tna22)
							ret = strings.ReplaceAll(ret, "Type1", tna2)
							ret = strings.ReplaceAll(ret, "Type2", tna22)
						}
						retls := ssp(strs(ret), "\n")
						delta := 0
						for _, rli := range retls {
							rli = strs(rli)
							if len(rli) > 0 && rli[0] == '}' {
								delta -= 1
							}
							funccode = append(funccode, U1(res("\t", 3+delta))...)
							funccode = append(funccode, U1(rli)...)
							if len(rli) > 0 && rli[len(rli)-1] == '{' {
								delta += 1
							}
							funccode = append(funccode, '\n')
						}
					} else {
						if ObjNilRet != "" {
							funccode = append(funccode, U1(res("\t", 2)+"case nil:\n")...)
							ret := res("\t", 3) + strings.ReplaceAll(ObjNilRet, "Obj1s", tpl(tna2)) + "\n"
							ret = strings.ReplaceAll(ret, "Obj1", tna2)
							ret = strings.ReplaceAll(ret, "Type1", tna2)
							ret = strings.ReplaceAll(ret, "Type2", "nil")
							retls := ssp(strs(ret), "\n")
							delta := 0
							for _, rli := range retls {
								rli = strs(rli)
								funccode = append(funccode, U1(res("\t", 3+delta))...)
								funccode = append(funccode, U1(rli)...)
								if len(rli) > 0 && rli[len(rli)-1] == '{' {
									delta += 1
								} else if len(rli) > 0 && rli[0] == '}' {
									delta -= 1
								}
							}
							funccode = append(funccode, '\n')
						}
						funccode = append(funccode, U1(res("\t", 2)+"default:\n")...)
						funccode = append(funccode, U1(res("\t", 3)+"switch ba2:=right.(type) {\n")...)
						for _, tna1 := range ts1 {
							if tna1 != "nil" {
								funccode = append(funccode, U1(res("\t", 3)+"case "+tna1+":\n")...)
								var ret string
								if objispl(tna2) && baispl(tna1) {
									ret = res("\t", 4) + strings.ReplaceAll(ObjsBasesRet, "TypeMaxs", tmas(tna2, tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Base2s", tpl(tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Base2", tna1)
									ret = strings.ReplaceAll(ret, "Type1", tna2)
									ret = strings.ReplaceAll(ret, "Type2", tna2)
								} else if objispl(tna2) && baispl(tna1) == false {
									ret = res("\t", 4) + strings.ReplaceAll(ObjsBaseRet, "TypeMaxs", tmas(tna2, tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Base2s", tpl(tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Base2", tna1)
									ret = strings.ReplaceAll(ret, "Type1", tna2)
									ret = strings.ReplaceAll(ret, "Type2", tna2)
								} else if objispl(tna2) == false && baispl(tna1) == false {
									ret = res("\t", 4) + strings.ReplaceAll(ObjBaseRet, "TypeMaxs", tmas(tna2, tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Base2s", tpl(tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Base2", tna1)
									ret = strings.ReplaceAll(ret, "Type1", tna2)
									ret = strings.ReplaceAll(ret, "Type2", tna2)
								} else if objispl(tna2) == false && baispl(tna1) {
									ret = res("\t", 4) + strings.ReplaceAll(ObjBasesRet, "TypeMaxs", tmas(tna2, tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna2, tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1s", tpl(tna2)), "Base2s", tpl(tna1))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Obj1", tna2), "Base2", tna1)
									ret = strings.ReplaceAll(ret, "Type1", tna2)
									ret = strings.ReplaceAll(ret, "Type2", tna2)
								}
								retls := ssp(strs(ret), "\n")
								delta := 0
								for _, rli := range retls {
									rli = strs(rli)
									if len(rli) > 0 && rli[0] == '}' {
										delta -= 1
									}
									funccode = append(funccode, U1(res("\t", 4+delta))...)
									funccode = append(funccode, U1(rli)...)
									if len(rli) > 0 && rli[len(rli)-1] == '{' {
										delta += 1
									}
									funccode = append(funccode, '\n')
								}
							}
						}
						if ObjNilRet != "" {
							funccode = append(funccode, U1(res("\t", 3)+"case nil:\n")...)
							ret := res("\t", 4) + strings.ReplaceAll(ObjNilRet, "Obj1s", tpl(tna2)) + "\n"
							ret = strings.ReplaceAll(ret, "Obj1", tna2)
							ret = strings.ReplaceAll(ret, "Type1", tna22)
							ret = strings.ReplaceAll(ret, "Type2", "nil")
							retls := ssp(strs(ret), "\n")
							delta := 0
							for _, rli := range retls {
								rli = strs(rli)
								funccode = append(funccode, U1(res("\t", 3+delta))...)
								funccode = append(funccode, U1(rli)...)
								if len(rli) > 0 && rli[len(rli)-1] == '{' {
									delta += 1
								} else if len(rli) > 0 && rli[0] == '}' {
									delta -= 1
								}
							}
							funccode = append(funccode, '\n')
						}
						funccode = append(funccode, U1(res("\t", 3)+"default:\n")...)
						funccode = append(funccode, U1(res("\t", 4)+strings.ReplaceAll(strings.ReplaceAll(ErrRet, "Type1", tna2), "Type2", tna22)+"\n")...)
						funccode = append(funccode, U1(res("\t", 3)+"}\n")...)
					}
				}
				funccode = append(funccode, U1(res("\t", 2)+"}\n")...)
			} else {
				if NilObjRet != "" || NilBaseRet != "" || NilNilRet != "" {
					funccode = append(funccode, U1(res("\t", 1)+"case nil:\n")...)
					if NilObjRet != "" || NilNilRet != "" {
						if NilObjRet != "" {
							funccode = append(funccode, U1(res("\t", 2)+"switch obj2:=ObjTypes.(type) {\n")...)
							for _, tna22 := range ts2 {
								if tna22 != "nil" {
									funccode = append(funccode, U1(res("\t", 2)+"case "+tna22+":\n")...)
									ret := res("\t", 3) + strings.ReplaceAll(NilObjRet, "Obj2s", tpl(tna2)) + "\n"
									ret = strings.ReplaceAll(ret, "Obj2", tna2)
									ret = strings.ReplaceAll(ret, "Type1", "nil")
									ret = strings.ReplaceAll(ret, "Type2", tna22)
									retls := ssp(strs(ret), "\n")
									delta := 0
									for _, rli := range retls {
										rli = strs(rli)
										funccode = append(funccode, U1(res("\t", 3+delta))...)
										funccode = append(funccode, U1(rli)...)
										if len(rli) > 0 && rli[len(rli)-1] == '{' {
											delta += 1
										} else if len(rli) > 0 && rli[0] == '}' {
											delta -= 1
										}
									}
									funccode = append(funccode, '\n')
								} else {
									if NilNilRet != "" {
										funccode = append(funccode, U1(res("\t", 2)+"case nil:\n")...)
										funccode = append(funccode, U1(res("\t", 3)+NilNilRet+"\n")...)
									}
									funccode = append(funccode, U1(res("\t", 2)+"default:\n")...)
									funccode = append(funccode, U1(res("\t", 3)+strings.ReplaceAll(strings.ReplaceAll(ErrRet, "Type1", "nil"), "Type2", tna22)+"\n")...)
								}
							}
						} else if NilNilRet != "" {
							for _, tna22 := range ts2 {
								if tna22 != "nil" {
								} else {
									if NilNilRet != "" {
										funccode = append(funccode, U1(res("\t", 2)+"case nil:\n")...)
										funccode = append(funccode, U1(res("\t", 3)+NilNilRet+"\n")...)
									}
									funccode = append(funccode, U1(res("\t", 2)+"default:\n")...)
									funccode = append(funccode, U1(res("\t", 3)+strings.ReplaceAll(strings.ReplaceAll(ErrRet, "Type1", "nil"), "Type2", "nil")+"\n")...)
								}
							}
						}
						funccode = append(funccode, U1(res("\t", 2)+"}\n")...)
					}
					if NilBaseRet != "" || NilNilRet != "" {
						funccode = append(funccode, U1(res("\t", 2)+"switch ba2:=BaseTypes.(type) {\n")...)
						if NilBaseRet != "" {
							for _, tna1 := range ts1 {
								if tna1 != "nil" {
									funccode = append(funccode, U1(res("\t", 2)+"case "+tna1+":\n")...)
									ret := res("\t", 3) + strings.ReplaceAll(ObjBaseRet, "Base2s", tpl(tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "Base2", tna1)
									ret = strings.ReplaceAll(ret, "Type1", "nil")
									ret = strings.ReplaceAll(ret, "Type2", tna1)
									retls := ssp(strs(ret), "\n")
									delta := 0
									for _, rli := range retls {
										rli = strs(rli)
										funccode = append(funccode, U1(res("\t", 3+delta))...)
										funccode = append(funccode, U1(rli)...)
										if len(rli) > 0 && rli[len(rli)-1] == '{' {
											delta += 1
										} else if len(rli) > 0 && rli[0] == '}' {
											delta -= 1
										}
									}
									funccode = append(funccode, '\n')
								} else {
									if NilNilRet != "" {
										funccode = append(funccode, U1(res("\t", 2)+"case nil:\n")...)
										funccode = append(funccode, U1(res("\t", 3)+NilNilRet+"\n")...)
									}
									funccode = append(funccode, U1(res("\t", 2)+"default:\n")...)
									funccode = append(funccode, U1(res("\t", 3)+strings.ReplaceAll(strings.ReplaceAll(ErrRet, "Type1", "nil"), "Type2", tna1)+"\n")...)
								}
							}
						} else if NilNilRet != "" {
							for _, tna22 := range ts2 {
								if tna22 != "nil" {
								} else {
									if NilNilRet != "" {
										funccode = append(funccode, U1(res("\t", 2)+"case nil:\n")...)
										funccode = append(funccode, U1(res("\t", 3)+NilNilRet+"\n")...)
									}
									funccode = append(funccode, U1(res("\t", 2)+"default:\n")...)
									funccode = append(funccode, U1(res("\t", 3)+strings.ReplaceAll(strings.ReplaceAll(ErrRet, "Type1", "nil"), "Type2", "nil")+"\n")...)
								}
							}
						}
						funccode = append(funccode, U1(res("\t", 2)+"}\n")...)
					}
				}
				funccode = append(funccode, U1(res("\t", 1)+"default:\n")...)
				funccode = append(funccode, U1(res("\t", 2)+"switch ba1:=left.(type) {\n")...)
				for _, tna1 := range ts1 {
					if tna1 != "nil" {
						funccode = append(funccode, U1(res("\t", 2)+"case "+tna1+":\n")...)
						funccode = append(funccode, U1(res("\t", 3)+"switch obj2:=right.(type) {\n")...)
						for _, tna22 := range ts2 {
							if tna22 != "nil" {
								funccode = append(funccode, U1(res("\t", 3)+"case "+tna22+":\n")...)
								var ret string
								if baispl(tna1) && objispl(tna22) {
									ret = res("\t", 4) + strings.ReplaceAll(BasesObjsRet, "TypeMaxs", tmas(tna1, tna22)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Obj2s", tpl(tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Obj2", tna22)
									ret = strings.ReplaceAll(ret, "Type1", tna1)
									ret = strings.ReplaceAll(ret, "Type2", tna1)
								} else if baispl(tna1) && objispl(tna22) == false {
									ret = res("\t", 4) + strings.ReplaceAll(BasesObjRet, "TypeMaxs", tmas(tna1, tna22)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Obj2s", tpl(tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Obj2", tna22)
									ret = strings.ReplaceAll(ret, "Type1", tna1)
									ret = strings.ReplaceAll(ret, "Type2", tna1)
								} else if baispl(tna1) == false && objispl(tna22) == false {
									ret = res("\t", 4) + strings.ReplaceAll(BaseObjRet, "TypeMaxs", tmas(tna1, tna22)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Obj2s", tpl(tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Obj2", tna22)
									ret = strings.ReplaceAll(ret, "Type1", tna1)
									ret = strings.ReplaceAll(ret, "Type2", tna1)
								} else if baispl(tna1) == false && objispl(tna22) {
									ret = res("\t", 4) + strings.ReplaceAll(BaseObjsRet, "TypeMaxs", tmas(tna1, tna22)) + "\n"
									ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Obj2s", tpl(tna22))
									ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Obj2", tna22)
									ret = strings.ReplaceAll(ret, "Type1", tna1)
									ret = strings.ReplaceAll(ret, "Type2", tna1)
								}
								retls := ssp(strs(ret), "\n")
								delta := 0
								for _, rli := range retls {
									rli = strs(rli)
									if len(rli) > 0 && rli[0] == '}' {
										delta -= 1
									}
									funccode = append(funccode, U1(res("\t", 4+delta))...)
									funccode = append(funccode, U1(rli)...)
									if len(rli) > 0 && rli[len(rli)-1] == '{' {
										delta += 1
									}
									funccode = append(funccode, '\n')
								}
							} else {
								if BaseNilRet != "" {
									funccode = append(funccode, U1(res("\t", 3)+"case nil:\n")...)
									ret := res("\t", 4) + strings.ReplaceAll(BaseNilRet, "Base1s", tpl(tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "Base1", tna1)
									ret = strings.ReplaceAll(ret, "Type1", tna1)
									ret = strings.ReplaceAll(ret, "Type2", "nil")
									retls := ssp(strs(ret), "\n")
									delta := 0
									for _, rli := range retls {
										rli = strs(rli)
										funccode = append(funccode, U1(res("\t", 3+delta))...)
										funccode = append(funccode, U1(rli)...)
										if len(rli) > 0 && rli[len(rli)-1] == '{' {
											delta += 1
										} else if len(rli) > 0 && rli[0] == '}' {
											delta -= 1
										}
									}
									funccode = append(funccode, '\n')
								}
								funccode = append(funccode, U1(res("\t", 3)+"default:\n")...)
								funccode = append(funccode, U1(res("\t", 4)+"switch ba2:=right.(type) {\n")...)
								for _, tna2 := range ts1 {
									if tna2 != "nil" {
										funccode = append(funccode, U1(res("\t", 4)+"case "+tna2+":\n")...)
										var ret string
										if baispl(tna1) && baispl(tna2) {
											ret = res("\t", 5) + strings.ReplaceAll(BasesBasesRet, "TypeMaxs", tmas(tna1, tna2)) + "\n"
											ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Base2s", tpl(tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Base2", tna2)
											ret = strings.ReplaceAll(ret, "Type1", tna1)
											ret = strings.ReplaceAll(ret, "Type2", tna2)
										} else if baispl(tna1) && baispl(tna2) == false {
											ret = res("\t", 5) + strings.ReplaceAll(BasesBaseRet, "TypeMaxs", tmas(tna1, tna2)) + "\n"
											ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Base2s", tpl(tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Base2", tna2)
											ret = strings.ReplaceAll(ret, "Type1", tna1)
											ret = strings.ReplaceAll(ret, "Type2", tna2)
										} else if baispl(tna1) == false && baispl(tna2) == false {
											ret = res("\t", 5) + strings.ReplaceAll(BaseBaseRet, "TypeMaxs", tmas(tna1, tna2)) + "\n"
											ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Base2s", tpl(tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Base2", tna2)
											ret = strings.ReplaceAll(ret, "Type1", tna1)
											ret = strings.ReplaceAll(ret, "Type2", tna2)
										} else if baispl(tna1) == false && baispl(tna2) {
											ret = res("\t", 5) + strings.ReplaceAll(BaseBasesRet, "TypeMaxs", tmas(tna1, tna2)) + "\n"
											ret = strings.ReplaceAll(ret, "TypeMax", tma(tna1, tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1s", tpl(tna1)), "Base2s", tpl(tna2))
											ret = strings.ReplaceAll(strings.ReplaceAll(ret, "Base1", tna1), "Base2", tna2)
											ret = strings.ReplaceAll(ret, "Type1", tna1)
											ret = strings.ReplaceAll(ret, "Type2", tna2)
										}
										retls := ssp(strs(ret), "\n")
										delta := 0
										for _, rli := range retls {
											rli = strs(rli)
											if len(rli) > 0 && rli[0] == '}' {
												delta -= 1
											}
											funccode = append(funccode, U1(res("\t", 5+delta))...)
											funccode = append(funccode, U1(rli)...)
											if len(rli) > 0 && rli[len(rli)-1] == '{' {
												delta += 1
											}
											funccode = append(funccode, '\n')
										}
									}
								}
								if BaseNilRet != "" {
									funccode = append(funccode, U1(res("\t", 4)+"case nil:\n")...)
									ret := res("\t", 5) + strings.ReplaceAll(BaseNilRet, "Base1s", tpl(tna1)) + "\n"
									ret = strings.ReplaceAll(ret, "Base1", tna1)
									ret = strings.ReplaceAll(ret, "Type1", tna1)
									ret = strings.ReplaceAll(ret, "Type2", "nil")
									retls := ssp(strs(ret), "\n")
									delta := 0
									for _, rli := range retls {
										rli = strs(rli)
										if len(rli) > 0 && rli[0] == '}' {
											delta -= 1
										}
										funccode = append(funccode, U1(res("\t", 3+delta))...)
										funccode = append(funccode, U1(rli)...)
										if len(rli) > 0 && rli[len(rli)-1] == '{' {
											delta += 1
										}
									}
									funccode = append(funccode, '\n')
								}
								funccode = append(funccode, U1(res("\t", 4)+"default:\n")...)
								funccode = append(funccode, U1(res("\t", 5)+strings.ReplaceAll(strings.ReplaceAll(ErrRet, "Type1", tna1), "Type2", tna2)+"\n")...)
								funccode = append(funccode, U1(res("\t", 4)+"}\n")...)
							}
						}
						funccode = append(funccode, U1(res("\t", 3)+"}\n")...)
					}
				}
				funccode = append(funccode, U1(res("\t", 2)+"}\n")...)
			}
		}
		funccode = append(funccode, U1(res("\t", 1)+"}\n")...)
		funccode = append(funccode, U1(res("\t", 1)+"return nil\n")...)
		funccode = append(funccode, U1(res("\t", 0)+"}\n")...)
		pr(s(funccode))
		return
	case "FileLinesCompare", "flc":
		notin2, notin1, sames := FileLinesCompare(os.Args[2], os.Args[3])
		outfile := "FileLinesCompare" + nowfnt() + ".log"
		ff := opennewf(outfile)
		ff.Write(U1("not in 2 " + os.Args[3] + " lines:\n"))
		for _, li := range notin2 {
			ff.Write(U1(li + "\n"))
		}
		ff.Write(U1("not in 1 " + os.Args[2] + " lines:\n"))
		for _, li := range notin1 {
			ff.Write(U1(li + "\n"))
		}
		ff.Write(U1("same lines:\n"))
		for _, li := range sames {
			ff.Write(U1(li + "\n"))
		}
		ff.Close()
		pr("成功输出到文件:", outfile)
		return
	case "DirFilesToStringAndJoin", "dftsj":
		ens, _ := os.ReadDir(os.Args[2])
		ctt := []byte{}
		for _, en := range ens {
			if !en.IsDir() {
				ctt = append(ctt, U1(senq(s(fir(os.Args[2]+"/"+en.Name())))+",\n")...)
			}
		}
		fiw(os.Args[2]+"dirfiles.tostring.join", ctt)
		return
	case "FilesToStringAndJoin", "ftsj":
		ctt := []byte{}
		for i := 2; i < len(os.Args); i += 1 {
			ctt = append(ctt, U1(senq(s(fir(os.Args[i])))+"\n,")...)
		}
		fiw(os.Args[2]+"files.tostring.join", ctt)
		return
	case "FilesJoin", "fj":
		ff := opennewf("filesjoin.log")
		for i := 2; i < len(os.Args); i += 1 {
			ff.Write(fir(os.Args[2]))
		}
		ff.Close()
		return
	case "FileSplit", "fs":
		ff := openf(os.Args[2])
		ffsize := fsize(ff)
		sepsize := sd(os.Args[3])
		buf := make([]byte, 256*1024)
		for i := i8(0); i < ffsize; i = sepsize {
			ff2 := opennewf(os.Args[2] + "." + ds(i/sepsize))
			for j := i8(0); j < sepsize; j += 1 {
				rd := i8(256 * 1024)
				if sepsize-j < 256*1024 {
					rd = sepsize - j
				}
				rdn, rde := ff.Read(buf[:rd])
				if rde == nil {
					ff2.Write(buf[:rdn])
				} else {
					wpr("read error", rde, "sepsize", sepsize, "sepcur", j, "motherfilesize", ffsize)
					break
				}
			}
			ff2.Close()
		}
		ff.Close()
		return
	case "MemIndexDirHttp", "midh":
		port := Is(1024 + rand.Intn(65536-10024))
		MemIndexDirHttp(os.Args[2], port)
		return
	case "MemIndexDirHttps", "midhs":
		port := Is(1024 + rand.Intn(65536-10024))
		MemIndexDirHttps(os.Args[2], port)
		return
	case "DirSumSha256":
		embeddedChecksum, err := DirSumSha256(os.Args[2])
		dpr("err", err)
		fiw(distd(os.Args[2])+".checksum", embeddedChecksum)
		return
	case "DirCmpOutFullFile", "dcoff":
		savename := "sha1files_compare_reuslt_" + nowfnt() + ".txt"
		dpr("保存到文件:", savename)
		DirCmpOutFullFile(os.Args[2], os.Args[3], savename)
		return
	case "FileKeyValFindNoVal", "fkvfnv":
		StringsSave(FileKeyValFindNoVal(os.Args[2]), firpdot(os.Args[2], "-fkvfnv."))
		return
	case "FileKeyValAllValUnique", "fkvavu":
		StringsSave(FileKeyValAllValUnique(os.Args[2]), firpdot(os.Args[2], "-fkvavu."))
		return
	case "FileKeyValAllKeyVal", "fkvakv":
		StringTableSave(FileKeyValAllKeyVal(os.Args[2]), "\t", firpdot(os.Args[2], "-fkvakv."))
		return
	case "FileKeyValReverseKeyValueSamePre", "fkvrkvsp":
		StringTableSave(FileKeyValReverseKeyValueSamePre(os.Args[2]), "\t", firpdot(os.Args[2], "-fkvrkvsp."))
		return
	case "FileKeyValReverseKeyValue", "fkvrkv":
		StringTableSave(FileKeyValReverseKeyValue(os.Args[2]), "\t", firpdot(os.Args[2], "-fkvrkv."))
		return
	case "FileKeyValKeySamePre", "fkvksp":
		StringTableSave(FileKeyValKeySamePre(os.Args[2]), "\t", firpdot(os.Args[2], "-fkvksp."))
		return
	case "FileLinesRemoveRepeat", "flrr":
		StringsSave(FileLinesRemoveRepeat(os.Args[2]), firpdot(os.Args[2], "-flrr."))
		return
	case "FileLinesRemoveRepeatSort", "flrrs":
		StringsSave(FileLinesRemoveRepeatSort(os.Args[2]), firpdot(os.Args[2], "-flrrs."))
		return
	case "FileLinesRegexFilter", "flrf":
		StringsSave(FileLinesRegexFilter(os.Args[2], os.Args[3]), firpdot(os.Args[2], "-flrf."))
		return
	case "FileLinesRegexFilterSort", "flrfs":
		StringsSave(FileLinesRegexFilterSort(os.Args[2], os.Args[3]), firpdot(os.Args[2], "-flrfs."))
		return
	case "FileLinesRegexRemove", "flrrm":
		StringsSave(FileLinesRegexRemove(os.Args[2], os.Args[3]), firpdot(os.Args[2], "-flrrm."))
		return
	case "FileLinesRegexRemoveSort", "flrrms":
		StringsSave(FileLinesRegexRemoveSort(os.Args[2], os.Args[3]), firpdot(os.Args[2], "-flrrms."))
		return
	case "FileLinesRegexReplaceWithExpr", "flrrwe":
		for i := 4; i < len(os.Args); i += 1 {
			StringsSave(FileLinesRegexReplace(os.Args[2], os.Args[3], os.Args[i]), os.Args[i]+".flrrwe")
		}
		return
	case "FileTableSortColumn", "ftsc":
		StringTableSave(FileTableSortColumn(os.Args[2], os.Args[3], sI(os.Args[4])), "\t", firpdot(os.Args[2], "-ftsc."))
		return
	case "FileTableRegexFilter", "ftrf":
		StringTableSave(FileTableRegexFilter(os.Args[2], os.Args[3], os.Args[4], sI(os.Args[5])), "\t", firpdot(os.Args[2], "-ftrf."))
		return
	case "FileTableRegexRemove", "ftrr":
		StringTableSave(FileTableRegexRemove(os.Args[2], os.Args[3], os.Args[4], sI(os.Args[5])), "\t", firpdot(os.Args[2], "-ftrr."))
		return
	case "FileTableDeleteColumn", "ftdc":
		StringTableSave(FileTableDeleteColumn(os.Args[2], os.Args[3], sI(os.Args[4])), "\t", firpdot(os.Args[2], "-ftdc."))
		return
	case "FileTableExchangeColumn", "ftec":
		StringTableSave(FileTableExchangeColumn(os.Args[2], os.Args[3], sI(os.Args[4]), sI(os.Args[5])), "\t", firpdot(os.Args[2], "-ftec."))
		return
	case "FileRemoveLineByFileLines", "frlbfl":
		StringsSave(FileRemoveLineByFileLines(os.Args[2], os.Args[3]), os.Args[2]+".frlbfl")
		return
	case "FileTableUnique", "ftcu":
		FileTableUnique()
		return
	case "FileTableSortUnique", "ftsu":
		FileTableSortUnique()
		return
	case "FileTableStatItemCount", "ftsic":
		FileTableStatItemCount()
		return
	case "FileTableRegexMatchDelete", "ftrmd":
		FileTableRegexMatchDelete()
		return
	case "FileTableRegexMatchReserve", "ftrmr":
		FileTableRegexMatchReserve()
		return
	case "mdx_source_rewrite":
		mdx_source_rewrite()
		return
	case "mdx_source_unique":
		mdx_source_unique()
		return
	case "mdx_source_append":
		mdx_source_append()
		return
	case "mdx_source_from_tncnn":
		mdx_source_from_tncnn()
		return
	case "distat":
		distat()
		return
	case "frdl":
		frdl()
		return
	case "disize":
		disizecmd()
		return
	case "digitsize":
		digitsize()
		return
	case "wlb":
		fiw("wlb-wu-src.7z", sourcecode)
		return
	case "dehex":
		//0x69, 0x6e, 0x66, 0x65, 0x72
		//hhhh
		//69,6e,68
		hexstr := os.Args[2]
		if fie(hexstr) {
			hexstr = s(fir(hexstr))
		}
		if si(hexstr, ",") != -1 {
			ls := ssp(hexstr, ",")
			zv := []byte{}
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				zv = append(zv, byte(hI(he)))
			}
			pr(string(zv))
		} else if si(hexstr, " ") != -1 {
			ls := ssp(hexstr, " ")
			zv := []byte{}
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				zv = append(zv, byte(hI(he)))
			}
			pr(string(zv))
		} else {
			zv := []byte{}
			for i := 0; i+2 < len(hexstr); i += 2 {
				zv = append(zv, byte(hI(hexstr[i:i+2])))
			}
			pr(string(zv))
		}
		return
	case "hex":
		//0x69, 0x6e, 0x66, 0x65, 0x72
		//hhhh
		//69,6e,68
		str := os.Args[2]
		if fie(str) {
			str = s(fir(str))
		}
		hv := []byte{}
		for _, bi := range str {
			hv = append(hv, U1(uuh(byte(bi))+" ")...)
		}
		pr(s(hv))
		return
	case "dedec":
		decstr := os.Args[2]
		if fie(decstr) {
			decstr = s(fir(decstr))
		}
		if si(decstr, ",") != -1 {
			ls := ssp(decstr, ",")
			zv := []byte{}
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				zv = append(zv, byte(sI(he)))
			}
			pr(string(zv))
		} else if si(decstr, " ") != -1 {
			ls := ssp(decstr, " ")
			zv := []byte{}
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				zv = append(zv, byte(sI(he)))
			}
			pr(string(zv))
		} else {
			zv := []byte{}
			for i := 0; i+2 < len(decstr); i += 2 {
				zv = append(zv, byte(sI(decstr[i:i+2])))
			}
			pr(string(zv))
		}
		return
	case "dec":
		str := os.Args[2]
		if fie(str) {
			str = s(fir(str))
		}
		hv := []byte{}
		for _, bi := range str {
			hv = append(hv, U1(uus(byte(bi))+" ")...)
		}
		pr(s(hv))
		return
	case "deb64":
		decstr := os.Args[2]
		if fie(decstr) {
			decstr = s(fir(decstr))
		}
		pr(string(zdeb64(U1(decstr))))
		return
	case "b64":
		str := s(os.Args[2])
		if fie(str) {
			str = s(fir(str))
		}
		pr(s(zenb64(U1(str))))
		return
	case "gocretevendor", "gocv":
		arg := os.Args[1]
		i := 1
		if arg == "gocreatevender" || arg == "gocv" {
			var dirpath string
			if i+1 < len(os.Args) {
				dirpath = distd(os.Args[i+1])
			} else {
				dirpath = dicur()
			}
			curpkg := str(dirpath[strings.LastIndex(dirpath, "/src/")+5:], "/\\ \r\n\t")

			gopath := distd(os.Getenv("GOPATH"))
			pr("GOPATH", gopath)
			anapkgs := func(pkgfiles []s) map[string]bool {
				pkgs := make(map[s]bool)
				importre := regexp.MustCompile("(?smi)^import\\s*[(](.*?)[)]")
				importre2 := regexp.MustCompile("(?smi)^import\\s+\"(.*?)\"")
				re3 := regexp.MustCompile("\"\\s*//.*")
				filis := make(map[string][]s)
				for _, fi := range pkgfiles {
					ctt := fir(fi)
					maes := importre.FindAllSubmatchIndex(ctt, 1)
					if len(maes) > 0 {
						ls := ssp(s(ctt[maes[0][2]:maes[0][3]]), "\n")
						lis := []s{}
						for _, li := range ls {
							li = strs(re3.ReplaceAllString(li, "\"")) //替换包引号加注解替换为引号
							var pkgname string
							marl := regexp.MustCompile("^[_a-zA-Z\\p{Han}]+[_a-zA-Z0-9\\p{Han}]*").FindStringSubmatch(li)
							if len(marl) > 0 {
								pkgname = marl[0]
							}
							li = str(li, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890 \r\n\t_")
							if len(li) > 0 {
								li = str(li, "\"")
								if pkgname == "" && strings.LastIndex(li, "/") != -1 {
									pkgname = li[strings.LastIndex(li, "/")+1:]
								}
								pkgs[li] = true
							}
						}
						filis[fi] = lis
					} else {
						maes := importre2.FindAllSubmatchIndex(ctt, 1)
						if len(maes) > 0 {
							pkg := s(ctt[maes[0][2]:maes[0][3]])
							pkg = strs(re3.ReplaceAllString(pkg, "\""))
							var pkgname string
							marl := regexp.MustCompile("^[_a-zA-Z\\p{Han}]+[_a-zA-Z0-9\\p{Han}]*").FindStringSubmatch(pkg)
							if len(marl) > 0 {
								pkgname = marl[0]
							}
							pkg = str(pkg, "\"")
							if pkgname == "" && strings.LastIndex(pkg, "/") != -1 {
								pkgname = pkg[strings.LastIndex(pkg, "/")+1:]
							}
							pkgs[pkg] = true
						}
					}
				}
				return pkgs
			}

			allpkg := make(map[s]bool)
			allpkg[curpkg] = true
			donepkg := make(map[s]bool)
			pkg_pkgs := make(map[s]map[s]bool)
			for {
				var curpkg s
				for pkg, _ := range allpkg {
					if donepkg[pkg] == false {
						curpkg = pkg
						break
					}
				}
				if curpkg == "" {
					break
				}
				pr("包读取:", curpkg)
				ens, _ := os.ReadDir(gopath + "src/" + curpkg)
				if len(ens) > 0 {
					var afi []string
					for _, en := range ens {
						if en.IsDir() == false && ssuf(en.Name(), "_test.go") == false && ssuf(en.Name(), ".go") {
							afi = append(afi, gopath+"src/"+curpkg+"/"+en.Name())
						}
					}
					pkgs := anapkgs(afi)
					deppkgs := make(map[s]bool)
					for pkg, _ := range pkgs {
						pkg = strs(pkg)
						if si(pkg, ".") != -1 && pkg != "" {
							allpkg[pkg] = true
							deppkgs[pkg] = true
						}
					}
					pkg_pkgs[curpkg] = deppkgs
				} else {
					pr("包没文件", curpkg)
				}
				donepkg[curpkg] = true
			}
			pr("包读取完毕, 共有", len(pkg_pkgs))
			for pkg, _ := range pkg_pkgs {
				wu.CopyDir(gopath+"src/"+pkg, gopath+"src/"+curpkg+"/vender/"+pkg)
			}
			pr("处理完毕")
		}
	case "goall", "goap", "gopkgdep", "goinherit", "gotype", "gointerface":
		arg := os.Args[1]
		i := 1
		if arg == "goap" || arg == "goall" { //go analysys pakcage;
			var dirpath string
			if i+1 < len(os.Args) {
				dirpath = distd(os.Args[i+1])
			} else {
				dirpath = dicur()
			}
			din := dina(dirpath)
			pkgdir := func(pa s) s {
				if strings.Index(pa, "/src/") != -1 {
					pkg := str(pa[strings.Index(pa, "/src/")+5:], "/\\ \r\n\t")
					//pr("pkg:", pkg)
					return pkg
				}
				return pa
			}
			subpkgdirs := make(map[string]bool)
			dialldi(dirpath, func(path string, islink bool, info os.DirEntry) error {
				subpkgdirs[pkgdir(path)] = true
				return nil
			})
			var afi []string
			diflrx(dirpath, dirpath, regexp.MustCompile(".*?[.]go$"), &afi)
			dpr("找到go文件", len(afi))
			importre := regexp.MustCompile("(?smi)^[ \t]*import\\s*[(](.*?)[)]")
			importre2 := regexp.MustCompile("(?smi)^[ \t]*import\\s+\"(.*?)\"")
			re3 := regexp.MustCompile("\"\\s*//.*")
			filis := make(map[string][]s)
			innerpkg_usedpkg := make(map[string]map[string]map[string]bool)
			for _, fi := range afi {
				ctt := fir(fi)
				maes := importre.FindAllSubmatchIndex(ctt, 1)
				if len(maes) > 0 {
					ls := ssp(s(ctt[maes[0][2]:maes[0][3]]), "\n")
					lis := []s{}
					for _, li := range ls {
						li = strs(re3.ReplaceAllString(li, "\"")) //替换包引号加注解替换为引号
						var pkgname string
						marl := regexp.MustCompile("^[_a-zA-Z\\p{Han}]+[_a-zA-Z0-9\\p{Han}]*").FindStringSubmatch(li)
						if len(marl) > 0 {
							pkgname = marl[0]
						}
						li = str(li, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890 \r\n\t_")
						if len(li) > 0 {
							li = str(li, "\"")
							if pkgname == "" && strings.LastIndex(li, "/") != -1 {
								pkgname = li[strings.LastIndex(li, "/")+1:]
							}
							lis = append(lis, li)
							if ssuf(fi, "_test.go") == false {
								if innerpkg_usedpkg[pkgdir(fidi(fi))] == nil {
									innerpkg_usedpkg[pkgdir(fidi(fi))] = make(map[string]map[string]bool)
								}
								re4func := regexp.MustCompile("(?sm)" + pkgname + "[.]([_a-zA-Z]+[_a-zA-Z0-9]*)[(]")
								maes := re4func.FindAllSubmatchIndex(ctt, -1)
								funccnt := 0
								if innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(li)] == nil {
									innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(li)] = make(map[s]bool)
								}
								for _, ma := range maes {
									funcname := s(ctt[ma[2]:ma[3]])
									innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(li)][funcname] = true
									funccnt += 1
								}
								re4type := regexp.MustCompile("(?sm)" + pkgname + "[.]([_a-zA-Z]+[_a-zA-Z0-9]*)[^(_a-zA-Z0-9\\p{Han})]")
								maes1 := re4type.FindAllSubmatchIndex(ctt, -1)
								funccnt1 := 0
								for _, ma := range maes1 {
									typename := s(ctt[ma[2]:ma[3]])
									innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(li)]["*"+typename] = true
									funccnt1 += 1
								}
								if funccnt+funccnt1 == 0 {
									innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(li)]["*no func,type-"+fi+"*"] = true
								}
								//innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(li)] = true
							}
						}
					}
					filis[fi] = lis
				} else {
					maes := importre2.FindAllSubmatchIndex(ctt, 1)
					if len(maes) > 0 {
						pkg := s(ctt[maes[0][2]:maes[0][3]])
						pkg = strs(re3.ReplaceAllString(pkg, "\""))
						var pkgname string
						marl := regexp.MustCompile("^[_a-zA-Z\\p{Han}]+[_a-zA-Z0-9\\p{Han}]*").FindStringSubmatch(pkg)
						if len(marl) > 0 {
							pkgname = marl[0]
						}
						pkg = str(pkg, "\"")
						if pkgname == "" && strings.LastIndex(pkg, "/") != -1 {
							pkgname = pkg[strings.LastIndex(pkg, "/")+1:]
						}
						filis[fi] = []s{pkg}
						if ssuf(fi, "_test.go") == false {
							if innerpkg_usedpkg[pkgdir(fidi(fi))] == nil {
								innerpkg_usedpkg[pkgdir(fidi(fi))] = make(map[string]map[string]bool)
							}
							re4func := regexp.MustCompile("(?sm)" + pkgname + "[.]([_a-zA-Z]+[_a-zA-Z0-9]*)[(]")
							maes := re4func.FindAllSubmatchIndex(ctt, -1)
							funccnt := 0
							if innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(pkg)] == nil {
								innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(pkg)] = make(map[s]bool)
							}
							for _, ma := range maes {
								funcname := s(ctt[ma[2]:ma[3]])
								innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(pkg)][funcname] = true
								funccnt += 1
							}
							re4type := regexp.MustCompile("(?sm)" + pkgname + "[.]([_a-zA-Z]+[_a-zA-Z0-9]*)[^(_a-zA-Z0-9\\p{Han})]")
							maes1 := re4type.FindAllSubmatchIndex(ctt, -1)
							funccnt1 := 0
							for _, ma := range maes1 {
								typename := s(ctt[ma[2]:ma[3]])
								innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(pkg)]["*"+typename] = true
								funccnt1 += 1
							}
							if funccnt+funccnt1 == 0 {
								innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(pkg)]["*no func,type-"+fi+"*"] = true
							}
							//innerpkg_usedpkg[pkgdir(fidi(fi))][pkgdir(pkg)] = true
						}
					}
				}
			}
			lifis := make(map[string][]s)
			for fi, lis := range filis {
				for _, li := range lis {
					f8, bf := lifis[li]
					if bf {
						lifis[li] = append(f8, fi)
					} else {
						lifis[li] = []s{fi}
					}
				}
			}
			ks := []s{}
			for k, _ := range lifis {
				ks = append(ks, k)
			}
			sort.Strings(ks)
			str := []byte("wugoap包列表\n")
			for _, k := range ks {
				str = append(str, U1(k+"\n")...)
			}
			str = append(str, U1("\nwugoap包所在文件列表\n")...)
			for _, k := range ks {
				sort.Strings(lifis[k])
				str = append(str, U1(k+"\n")...)
				for _, fi := range lifis[k] {
					str = append(str, U1("\t"+fi+"\n")...)
				}
			}
			pr("开始处理:内部依赖树")
			str = append(str, U1("\nwugoa内部依赖树\n")...)
			basepkgs := make(map[string]bool)
			for k, v := range innerpkg_usedpkg {
				dotpkgcnt := 0
				for k1, _ := range v {
					if subpkgdirs[k1] {
						dotpkgcnt += 1
						break
					}
				}
				if dotpkgcnt == 0 {
					basepkgs[k] = true
				}
			}
			pr("开始处理:基础包个数", len(basepkgs))
			/*
				finddep := func(pkg string) (deps []s) {
					for innerpkg, subpkg := range innerpkg_usedpkg {
						for dep, _ := range subpkg {
							if dep == pkg {
								deps = append(deps, innerpkg)
								break
							}
						}
					}
					return deps
				}
			*/
			finddep := func(pkg string) (deps map[s]map[s]bool) {
				deps = make(map[s]map[s]bool)
				for innerpkg, subpkg := range innerpkg_usedpkg {
					for dep, funcs := range subpkg {
						if dep == pkg {
							deps[innerpkg] = funcs
							break
						}
					}
				}
				return deps
			}
			/*
				in := func(cur s, pss ...[]s) bool {
					for _, ps := range pss {
						for _, p := range ps {
							if cur == p {
								return true
							}
						}
					}
					return false
				}
			*/
			in1 := func(cur s, ps ...s) bool {
				for _, p := range ps {
					if cur == p {
						return true
					}
				}
				return false
			}
			fm2s := func(v map[string]bool) (kk s) {
				kk += "["
				kks := []s{}
				for fn, _ := range v {
					kks = append(kks, fn)
				}
				sort.Strings(kks)
				kk += sjoin(kks, ",")
				kk += "]"
				return kk
			}
			for basepkg, _ := range basepkgs {
				str = append(str, U1(basepkg+" 基础包-无内部依赖,'*'表示使用了上层类型,否则是函数\n")...)
				tabn := 1
				deps := finddep(basepkg)
				//pr("开始处理1:基础包", basepkg)
				for dep, funcs := range deps {
					//if in(dep, []s{basepkg}) {
					if in1(dep, basepkg) {
						continue
					}
					deps1 := finddep(dep)
					str = append(str, U1(reas('\t', tabn)+dep+"\t"+fm2s(funcs)+"\n")...)
					//pr("开始处理2:基础包", dep)
					for dep1, funcs := range deps1 {
						//if in(dep1, []s{basepkg}, deps) {
						if in1(dep1, basepkg, dep) {
							continue
						}
						deps2 := finddep(dep1)
						str = append(str, U1(reas('\t', tabn+1)+dep1+"\t"+fm2s(funcs)+"\n")...)
						//pr("开始处理3:基础包", dep1)
						for dep3, funcs := range deps2 {
							//if in(dep3, []s{basepkg}, deps, deps1) {
							if in1(dep3, basepkg, dep, dep1) {
								continue
							}
							deps4 := finddep(dep3)
							str = append(str, U1(reas('\t', tabn+2)+dep3+"\t"+fm2s(funcs)+"\n")...)
							//pr("开始处理4:基础包", dep3)
							for dep5, funcs := range deps4 {
								//if in(dep5, []s{basepkg}, deps, deps1, deps2) {
								if in1(dep5, basepkg, dep, dep1, dep3) {
									continue
								}
								deps6 := finddep(dep5)
								str = append(str, U1(reas('\t', tabn+3)+dep5+"\t"+fm2s(funcs)+"\n")...)
								//pr("开始处理5:基础包", dep5)
								for dep7, funcs := range deps6 {
									//if in(dep7, []s{basepkg}, deps, deps1, deps4) {
									if in1(dep5, basepkg, dep, dep1, dep3, dep5) {
										continue
									}
									deps8 := finddep(dep7)
									str = append(str, U1(reas('\t', tabn+4)+dep7+"\t"+fm2s(funcs)+"\n")...)
									//pr("开始处理6:基础包", dep7)
									for dep9, funcs := range deps8 {
										//if in(dep9, []s{basepkg}, deps, deps1, deps4, deps6) {
										if in1(dep5, basepkg, dep, dep1, dep3, dep5, dep7) {
											continue
										}
										deps10 := finddep(dep9)
										str = append(str, U1(reas('\t', tabn+5)+dep9+"\t"+fm2s(funcs)+"\n")...)
										//pr("开始处理7:基础包", dep9)
										for dep11, funcs := range deps10 {
											//if in(dep11, []s{basepkg}, deps, deps1, deps4, deps6, deps8) {
											if in1(dep5, basepkg, dep, dep1, dep3, dep5, dep7, dep9) {
												continue
											}
											deps12 := finddep(dep11)
											str = append(str, U1(reas('\t', tabn+6)+dep11+"\t"+fm2s(funcs)+"\n")...)
											//pr("开始处理8:基础包", dep11)
											for dep13, funcs := range deps12 {
												//if in(dep13, []s{basepkg}, deps, deps1, deps4, deps6, deps8, deps10) {
												if in1(dep5, basepkg, dep, dep1, dep3, dep5, dep7, dep9, dep11) {
													continue
												}
												deps14 := finddep(dep13)
												str = append(str, U1(reas('\t', tabn+7)+dep13+"\t"+fm2s(funcs)+"\n")...)
												//pr("开始处理9:基础包", dep13)
												for dep15, funcs := range deps14 {
													//if in(dep15, []s{basepkg}, deps, deps1, deps4, deps6, deps8, deps10, deps12) {
													if in1(dep5, basepkg, dep, dep1, dep3, dep5, dep7, dep9, dep13) {
														continue
													}
													deps16 := finddep(dep15)
													str = append(str, U1(reas('\t', tabn+8)+dep15+"\t"+fm2s(funcs)+"\n")...)
													//pr("开始处理10:基础包", dep15)
													for dep17, funcs := range deps16 {
														//if in(dep17, []s{basepkg}, deps, deps1, deps4, deps6, deps8, deps10, deps12, deps14) {
														if in1(dep5, basepkg, dep, dep1, dep3, dep5, dep7, dep9, dep15) {
															continue
														}
														deps18 := finddep(dep17)
														str = append(str, U1(reas('\t', tabn+9)+dep17+"\t"+fm2s(funcs)+"\n")...)
														//pr("开始处理11:基础包", dep17)
														if len(deps18) > 0 {
															for dep19, funcs := range deps18 {
																str = append(str, U1(reas('\t', tabn+10)+dep19+"\t"+fm2s(funcs)+"\t达到最大层级,未检测下一级依赖\n")...)
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
			pr("处理完毕:内部依赖树")
			fiw("wugoap_"+din+".log", U1(str))
		}
		if arg == "gopkgdep" || arg == "goall" {
			var dirpath string
			if i+1 < len(os.Args) {
				dirpath = distd(os.Args[i+1])
			} else {
				dirpath = dicur()
			}
			din := dina(dirpath)
			curpkg := str(dirpath[strings.LastIndex(dirpath, "/src/")+5:], "/\\ \r\n\t")

			gopath := distd(os.Getenv("GOPATH"))
			pr("GOPATH", gopath)
			anapkgs := func(pkgfiles []s) map[string]bool {
				pkgs := make(map[s]bool)
				importre := regexp.MustCompile("(?smi)^[ \t]*import\\s*[(](.*?)[)]")
				importre2 := regexp.MustCompile("(?smi)^[ \t]*import\\s+\"(.*?)\"")
				re3 := regexp.MustCompile("\"\\s*//.*")
				filis := make(map[string][]s)
				for _, fi := range pkgfiles {
					ctt := fir(fi)
					maes := importre.FindAllSubmatchIndex(ctt, 1)
					if len(maes) > 0 {
						ls := ssp(s(ctt[maes[0][2]:maes[0][3]]), "\n")
						lis := []s{}
						for _, li := range ls {
							li = strs(re3.ReplaceAllString(li, "\"")) //替换包引号加注解替换为引号
							var pkgname string
							marl := regexp.MustCompile("^[_a-zA-Z\\p{Han}]+[_a-zA-Z0-9\\p{Han}]*").FindStringSubmatch(li)
							if len(marl) > 0 {
								pkgname = marl[0]
							}
							li = str(li, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890 \r\n\t_")
							if len(li) > 0 {
								li = str(li, "\"")
								if pkgname == "" && strings.LastIndex(li, "/") != -1 {
									pkgname = li[strings.LastIndex(li, "/")+1:]
								}
								pkgs[li] = true
							}
						}
						filis[fi] = lis
					} else {
						maes := importre2.FindAllSubmatchIndex(ctt, 1)
						if len(maes) > 0 {
							pkg := s(ctt[maes[0][2]:maes[0][3]])
							pkg = strs(re3.ReplaceAllString(pkg, "\""))
							var pkgname string
							marl := regexp.MustCompile("^[_a-zA-Z\\p{Han}]+[_a-zA-Z0-9\\p{Han}]*").FindStringSubmatch(pkg)
							if len(marl) > 0 {
								pkgname = marl[0]
							}
							pkg = str(pkg, "\"")
							if pkgname == "" && strings.LastIndex(pkg, "/") != -1 {
								pkgname = pkg[strings.LastIndex(pkg, "/")+1:]
							}
							pkgs[pkg] = true
						}
					}
				}
				return pkgs
			}

			allpkg := make(map[s]bool)
			allpkg[curpkg] = true
			donepkg := make(map[s]bool)
			pkg_pkgs := make(map[s]map[s]bool)
			for {
				var curpkg s
				for pkg, _ := range allpkg {
					if donepkg[pkg] == false {
						curpkg = pkg
						break
					}
				}
				if curpkg == "" {
					break
				}
				pr("包读取:", curpkg)
				ens, _ := os.ReadDir(gopath + "src/" + curpkg)
				if len(ens) > 0 {
					var afi []string
					for _, en := range ens {
						if en.IsDir() == false && ssuf(en.Name(), "_test.go") == false && ssuf(en.Name(), ".go") {
							afi = append(afi, gopath+"src/"+curpkg+"/"+en.Name())
						}
					}
					pkgs := anapkgs(afi)
					deppkgs := make(map[s]bool)
					for pkg, _ := range pkgs {
						pkg = strs(pkg)
						if si(pkg, ".") != -1 && pkg != "" {
							allpkg[pkg] = true
							deppkgs[pkg] = true
						}
					}
					pkg_pkgs[curpkg] = deppkgs
				} else {
					pr("包没文件", curpkg)
				}
				donepkg[curpkg] = true
			}
			pr("包读取完毕, 共有", len(pkg_pkgs))
			var printnextpkg func(bs U1, prepkgs []any, pkgs9 map[s]bool)
			printnextpkg = func(bs U1, prepkgs []any, pkgs9 map[s]bool) {
				for pkg9, _ := range pkgs9 {
					if in(pkg9, prepkgs...) {
						continue
					}
					bs = append(bs, U1(reas('\t', 10)+pkg9+"\n")...)
					pkgs10, _ := pkg_pkgs[pkg9]
					if len(pkgs10) > 0 {
						printnextpkg(bs, append(prepkgs, pkg9), pkgs10)
					}
				}
			}
			bs := U1{}
			bs = append(bs, U1("wupkgdep 所有包\n")...)
			pkgls := []s{}
			for pkg, _ := range pkg_pkgs {
				pkgls = append(pkgls, pkg)
			}
			sort.Strings(pkgls)
			for _, pkg := range pkgls {
				bs = append(bs, U1(reas('\t', 0)+pkg+"\n")...)
			}

			bs = append(bs, U1("\nwupkgdep 依赖树\n")...)
			bs = append(bs, U1(reas('\t', 0)+curpkg+"\n")...)
			pkgs := pkg_pkgs[curpkg]
			for pkg, _ := range pkgs {
				if in(pkg, curpkg) {
					continue
				}
				bs = append(bs, U1(reas('\t', 1)+pkg+"\n")...)
				pkgs1, _ := pkg_pkgs[pkg]
				if len(pkgs1) > 0 {
					for pkg1, _ := range pkgs1 {
						if in(pkg1, curpkg, pkg) {
							continue
						}
						bs = append(bs, U1(reas('\t', 2)+pkg1+"\n")...)
						pkgs2, _ := pkg_pkgs[pkg1]
						if len(pkgs2) > 0 {
							for pkg2, _ := range pkgs2 {
								if in(pkg2, curpkg, pkg, pkg1) {
									continue
								}
								bs = append(bs, U1(reas('\t', 3)+pkg2+"\n")...)
								pkgs3, _ := pkg_pkgs[pkg2]
								if len(pkgs3) > 0 {
									for pkg3, _ := range pkgs3 {
										if in(pkg3, curpkg, pkg, pkg1, pkg2) {
											continue
										}
										bs = append(bs, U1(reas('\t', 4)+pkg3+"\n")...)
										pkgs4, _ := pkg_pkgs[pkg3]
										if len(pkgs4) > 0 {
											for pkg4, _ := range pkgs4 {
												if in(pkg4, curpkg, pkg, pkg1, pkg2, pkg3) {
													continue
												}
												bs = append(bs, U1(reas('\t', 5)+pkg4+"\n")...)
												pkgs5, _ := pkg_pkgs[pkg4]
												if len(pkgs5) > 0 {
													for pkg5, _ := range pkgs5 {
														if in(pkg5, curpkg, pkg, pkg1, pkg2, pkg3, pkg4) {
															continue
														}
														bs = append(bs, U1(reas('\t', 6)+pkg5+"\n")...)
														pkgs6, _ := pkg_pkgs[pkg5]
														if len(pkgs6) > 0 {
															for pkg6, _ := range pkgs6 {
																if in(pkg6, curpkg, pkg, pkg1, pkg2, pkg3, pkg4, pkg5) {
																	continue
																}
																bs = append(bs, U1(reas('\t', 7)+pkg6+"\n")...)
																pkgs7, _ := pkg_pkgs[pkg6]
																if len(pkgs7) > 0 {
																	for pkg7, _ := range pkgs7 {
																		if in(pkg7, curpkg, pkg, pkg1, pkg2, pkg3, pkg4, pkg5, pkg6) {
																			continue
																		}
																		bs = append(bs, U1(reas('\t', 8)+pkg7+"\n")...)
																		pkgs8, _ := pkg_pkgs[pkg7]
																		if len(pkgs8) > 0 {
																			for pkg8, _ := range pkgs8 {
																				if in(pkg8, curpkg, pkg, pkg1, pkg2, pkg3, pkg4, pkg5, pkg6, pkg7) {
																					continue
																				}
																				bs = append(bs, U1(reas('\t', 9)+pkg8+"\n")...)
																				pkgs9, _ := pkg_pkgs[pkg8]
																				if len(pkgs9) > 0 {
																					for pkg9, _ := range pkgs9 {
																						if in(pkg9, curpkg, pkg, pkg1, pkg2, pkg3, pkg4, pkg5, pkg6, pkg7, pkg8) {
																							continue
																						}
																						bs = append(bs, U1(reas('\t', 10)+pkg9+"\n")...)
																						pkgs10, _ := pkg_pkgs[pkg9]
																						if len(pkgs10) > 0 {
																							for pkg10, _ := range pkgs10 {
																								if in(pkg10, curpkg, pkg, pkg1, pkg2, pkg3, pkg4, pkg5, pkg6, pkg7, pkg8, pkg9) {
																									continue
																								}
																								bs = append(bs, U1(reas('\t', 11)+pkg10+"\n")...)
																								pkgs11, _ := pkg_pkgs[pkg9]
																								if len(pkgs11) > 0 {
																									printnextpkg(bs, []any{curpkg, pkg, pkg1, pkg2, pkg3, pkg4, pkg5, pkg6, pkg7, pkg8, pkg9, pkg10}, pkgs11)
																								}
																							}
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
			fiw("wugopkgdep_"+din+".log", bs)
			pr("处理完毕")
		}
		if arg == "gotype" || arg == "goall" { //go analysys pakcage;
			var dirpath string
			if i+1 < len(os.Args) {
				dirpath = distd(os.Args[i+1])
			} else {
				dirpath = dicur()
			}
			din := dina(dirpath)
			ens, _ := os.ReadDir(dirpath)
			//找出所有类型名字
			getalltype := regexp.MustCompile("(?smi)^[ \t]*type\\s+([_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*)\\s+struct[^{]*{([^}]*)}")
			typenames := []s{}
			typename_menb := make(map[s]s)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mas := getalltype.FindAllStringSubmatch(s(ctt), -1)
				for _, ma := range mas {
					typenames = append(typenames, ma[1])
					member := regexp.MustCompile("(?ism)^\\s*//[^\r\n]*").ReplaceAllString(ma[2], "")
					memberls := strings.Split(member, "\n")
					meli := ""
					for _, me := range memberls {
						me = strs(me)
						if me != "" {
							meli += me + "\n"
						}
					}
					typename_menb[ma[1]] = meli
				}
			}
			//找出所有类型方法
			memberfuncre := "(?smi)^[ \t]*func\\s+[(][^)]*[^_a-zA-Z0-9\\p{Han}]__typename__\\s*[)]\\s*([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]"
			type_funcs := make(map[s]map[s]bool)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				for _, name := range typenames {
					regex := sra(memberfuncre, "__typename__", name)
					mas := regexp.MustCompile(regex).FindAllStringSubmatch(s(ctt), -1)
					for _, ma := range mas {
						if type_funcs[name] == nil {
							type_funcs[name] = make(map[s]bool)
						}
						type_funcs[name][ma[1]] = true
					}
				}
			}
			bs := U1{}
			bs = append(bs, U1("wugotype类型与类型函数, 共有"+Is(len(typenames))+"个\n")...)
			sort.Strings(typenames)
			for _, na := range typenames {
				bs = append(bs, U1(reas('\t', 0)+na+"\n")...)
				members := ssp(typename_menb[na], "\n")
				sort.Strings(members)
				for _, me := range members {
					if me == "" {
						continue
					}
					bs = append(bs, U1(reas('\t', 1)+"*"+me+"\n")...)
				}
				fus := type_funcs[na]
				fus1 := []s{}
				for funa, _ := range fus {
					fus1 = append(fus1, funa)
				}
				sort.Strings(fus1)
				for _, fu := range fus1 {
					bs = append(bs, U1(reas('\t', 1)+fu+"\n")...)
				}
			}
			//找出全局方法
			getgfuncs := regexp.MustCompile("(?smi)func\\s+([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]")
			gfunc := make(map[s]bool)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mas := getgfuncs.FindAllStringSubmatch(s(ctt), -1)
				for _, ma := range mas {
					gfunc[ma[1]] = true
				}
			}
			gfuncs := []s{}
			for k, _ := range gfunc {
				gfuncs = append(gfuncs, k)
			}
			sort.Strings(gfuncs)
			bs = append(bs, U1("wugotype全局函数, 共有"+Is(len(gfuncs))+"个\n")...)
			for _, na := range gfuncs {
				bs = append(bs, U1(reas('\t', 1)+na+"\n")...)
			}
			fiw("wugotype_"+din+".log", bs)
			pr("处理完毕")
		}
		if arg == "goinherit" || arg == "goall" { //go analysys pakcage;
			var dirpath string
			if i+1 < len(os.Args) {
				dirpath = distd(os.Args[i+1])
			} else {
				dirpath = dicur()
			}
			din := dina(dirpath)
			ens, _ := os.ReadDir(dirpath)
			//找出所有类型名字1
			getalltype := regexp.MustCompile("(?smi)^[ \t]*type\\s+([_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*)\\s+struct[^{]*{([^}]*)}")
			typenames := []s{}
			typename_menb := make(map[s]s)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mas := getalltype.FindAllStringSubmatch(s(ctt), -1)
				for _, ma := range mas {
					typenames = append(typenames, ma[1])
					member := regexp.MustCompile("(?ism)^\\s*//[^\r\n]*").ReplaceAllString(ma[2], "")
					memberls := strings.Split(member, "\n")
					meli := ""
					for _, me := range memberls {
						me = strs(me)
						if me != "" {
							meli += me + "\n"
						}
					}
					typename_menb[ma[1]] = meli
				}
			}
			//找出所有类型名字2:type Header map[string][]string
			getalltype2 := regexp.MustCompile("(?smi)^[ \t]*type\\s+([_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*)\\s+([^ \r\n\t]+)")
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mas := getalltype2.FindAllStringSubmatch(s(ctt), -1)
				for _, ma := range mas {
					if len(ma) > 0 && ma[2] != "struct" && ma[2] != "interface" {
						typenames = append(typenames, ma[1])
						typename_menb[ma[1]] = ma[2] + "\n"
					}
				}
			}

			//找出所有类型方法
			memberfuncre := "(?sm)^[ \t]*func\\s+[(][^)]*[^_a-zA-Z0-9\\p{Han}]__typename__\\s*[)]\\s*([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]"
			type_funcs := make(map[s]map[s]bool)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				for _, name := range typenames {
					regex := sra(memberfuncre, "__typename__", name)
					mais := regexp.MustCompile(regex).FindAllStringSubmatchIndex(s(ctt), -1)
					for _, mai := range mais {
						paramed := mai[1] + bytes.Index(ctt[mai[1]:], U1(")"))
						if type_funcs[name] == nil {
							type_funcs[name] = make(map[s]bool)
						}
						if paramed != -1 {
							if bytes.Index(ctt[paramed+1:], U1("{")) != -1 {
								paramed = paramed + 1 + bytes.Index(ctt[paramed+1:], U1("{"))
							} else {
								paramed += 1
							}
							rl := regexp.MustCompile("[\r\n]+").ReplaceAll(ztrs(ctt[mai[1]-1:paramed]), U1(" "))
							rl = regexp.MustCompile("[ \t]+").ReplaceAll(rl, U1(" "))
							rl = regexp.MustCompile("[)]\\s+[(]").ReplaceAll(rl, U1(")("))
							rls := strings.ReplaceAll(s(rl), ", ", ",")
							rls = strings.ReplaceAll(s(rls), "( ", "(")
							rls = strings.ReplaceAll(s(rls), " )", ")")
							type_funcs[name][s(ctt[mai[2]:mai[3]])+s(rls)] = true
						} else {
							type_funcs[name][s(ctt[mai[2]:mai[3]])] = true
						}
					}
				}
			}
			//找出所有类型方法2
			memberfuncre2 := "(?sm)^[ \t]*func\\s+[(]\\s*__typename__\\s*[)]\\s*([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]"
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				for _, name := range typenames {
					regex := sra(memberfuncre2, "__typename__", name)
					mais := regexp.MustCompile(regex).FindAllStringSubmatchIndex(s(ctt), -1)
					for _, mai := range mais {
						paramed := mai[1] + bytes.Index(ctt[mai[1]:], U1(")"))
						if type_funcs[name] == nil {
							type_funcs[name] = make(map[s]bool)
						}
						if paramed != -1 {
							if bytes.Index(ctt[paramed+1:], U1("{")) != -1 {
								paramed = paramed + 1 + bytes.Index(ctt[paramed+1:], U1("{"))
							} else {
								paramed += 1
							}
							rl := regexp.MustCompile("[\r\n]+").ReplaceAll(ztrs(ctt[mai[1]-1:paramed]), U1(" "))
							rl = regexp.MustCompile("[ \t]+").ReplaceAll(rl, U1(" "))
							rl = regexp.MustCompile("[)]\\s+[(]").ReplaceAll(rl, U1(")("))
							rls := strings.ReplaceAll(s(rl), ", ", ",")
							rls = strings.ReplaceAll(s(rls), "( ", "(")
							rls = strings.ReplaceAll(s(rls), " )", ")")
							type_funcs[name][s(ctt[mai[2]:mai[3]])+s(rls)] = true
						} else {
							type_funcs[name][s(ctt[mai[2]:mai[3]])] = true
						}
					}
				}
			}
			bs := U1{}
			bs = append(bs, U1("wugotype类型与类型函数, 共有"+Is(len(typenames))+"个\n")...)
			sort.Strings(typenames)
			for _, na := range typenames {
				bs = append(bs, U1(reas('\t', 0)+na+"\n")...)
				members := ssp(typename_menb[na], "\n")
				sort.Strings(members)
				for _, me := range members {
					if me == "" {
						continue
					}
					if strings.IndexAny(me, " \t") == -1 {
						inheritm := make(map[string]bool)
						inheritls := []s{}
						inheritm[me] = true
						members1 := ssp(typename_menb[me], "\n")
						inheritls = append(inheritls, me)
						for _, na1 := range members1 {
							if strings.IndexAny(na1, " \t") == -1 {
								inheritm[na1] = true
								inheritls = append(inheritls, na1)
								members2 := ssp(typename_menb[na1], "\n")
								for _, na2 := range members2 {
									if strings.IndexAny(na2, " \t") == -1 {
										inheritm[na2] = true
										inheritls = append(inheritls, na2)
										members3 := ssp(typename_menb[na2], "\n")
										for _, na3 := range members3 {
											if strings.IndexAny(na3, " \t") == -1 {
												inheritm[na3] = true
												inheritls = append(inheritls, na3)
												members4 := ssp(typename_menb[na3], "\n")
												for _, na4 := range members4 {
													if strings.IndexAny(na4, " \t") == -1 {
														inheritm[na4] = true
														inheritls = append(inheritls, na4)
														members5 := ssp(typename_menb[na4], "\n")
														for _, na5 := range members5 {
															if strings.IndexAny(na5, " \t") == -1 {
																inheritm[na5] = true
																inheritls = append(inheritls, na5)
																members6 := ssp(typename_menb[na5], "\n")
																for _, na6 := range members6 {
																	if strings.IndexAny(na6, " \t") == -1 {
																		inheritm[na6] = true
																		inheritls = append(inheritls, na6)
																		members7 := ssp(typename_menb[na6], "\n")
																		for _, na7 := range members7 {
																			if strings.Index(na7, " \t") == -1 {
																				inheritm[na7] = true
																				inheritls = append(inheritls, na7)
																			}
																		}
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
						donem := make(map[s]bool)
						for inhi, inhefuncna := range inheritls {
							if inhefuncna == "" {
								continue
							}
							if donem[inhefuncna] == false {
								donem[inhefuncna] = true
								fus := type_funcs[inhefuncna]
								fus1 := []s{}
								for funa, _ := range fus {
									fus1 = append(fus1, funa)
								}
								sort.Strings(fus1)
								bs = append(bs, U1(reas('\t', 1)+Is(inhi)+":"+inhefuncna+"\n")...)
								for _, fu := range fus1 {
									bs = append(bs, U1(reas('\t', 1)+Is(inhi)+":"+fu+"\n")...)
								}
							}
						}
					}
					bs = append(bs, U1(reas('\t', 1)+"*"+me+"\n")...)
				}
				fus := type_funcs[na]
				fus1 := []s{}
				for funa, _ := range fus {
					fus1 = append(fus1, funa)
				}
				sort.Strings(fus1)
				for _, fu := range fus1 {
					bs = append(bs, U1(reas('\t', 1)+fu+"\n")...)
				}
			}
			//找出全局方法
			getgfuncs := regexp.MustCompile("(?sm)^[ \t]*func\\s+([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]")
			gfunc := make(map[s]bool)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mais := getgfuncs.FindAllStringSubmatchIndex(s(ctt), -1)
				for _, mai := range mais {
					paramed := mai[1] + bytes.Index(ctt[mai[1]:], U1(")"))
					if paramed != -1 {
						if bytes.Index(ctt[paramed+1:], U1("{")) != -1 {
							paramed = paramed + 1 + bytes.Index(ctt[paramed+1:], U1("{"))
						} else {
							paramed += 1
						}
						rl := regexp.MustCompile("[\r\n]+").ReplaceAll(ztrs(ctt[mai[1]-1:paramed]), U1(" "))
						rl = regexp.MustCompile("[ \t]+").ReplaceAll(rl, U1(" "))
						rl = regexp.MustCompile("[)]\\s+[(]").ReplaceAll(rl, U1(")("))
						rls := strings.ReplaceAll(s(rl), ", ", ",")
						rls = strings.ReplaceAll(s(rls), "( ", "(")
						rls = strings.ReplaceAll(s(rls), " )", ")")
						gfunc[s(ctt[mai[2]:mai[3]])+s(rls)] = true
					} else {
						gfunc[s(ctt[mai[2]:mai[3]])] = true
					}
				}
			}
			gfuncs := []s{}
			for k, _ := range gfunc {
				gfuncs = append(gfuncs, k)
			}
			sort.Strings(gfuncs)
			bs = append(bs, U1("wugotype全局函数, 共有"+Is(len(gfuncs))+"个\n")...)
			for _, na := range gfuncs {
				bs = append(bs, U1(reas('\t', 1)+na+"\n")...)
			}
			fiw("wugoinherit_"+din+".log", bs)
			pr("处理完毕")
		}
		if arg == "gointerface" || arg == "goall" { //go analysys pakcage;
			var dirpath string
			if i+1 < len(os.Args) {
				dirpath = distd(os.Args[i+1])
			} else {
				dirpath = dicur()
			}
			din := dina(dirpath)
			ens, _ := os.ReadDir(dirpath)
			//找出所有接口类型名字
			intfregex := regexp.MustCompile("(?smi)^[ \t]*type\\s+([_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*)\\s+interface[^{]*{([^}]*)}")
			intfnas := []s{}
			intfna_funcs := make(map[s]map[s]bool)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mas := intfregex.FindAllStringSubmatch(s(ctt), -1)
				for _, ma := range mas {
					intfnas = append(intfnas, ma[1])
					member := regexp.MustCompile("(?ism)^\\s*//[^\r\n]*").ReplaceAllString(ma[2], "")
					memberls := strings.Split(member, "\n")
					for _, me := range memberls {
						me = strs(me)
						if me == "" {
							continue
						}
						fumas := regexp.MustCompile("^[_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*[ \t]*[\\(][^\\)]*[\\)]").FindStringSubmatch(me)
						if len(fumas) > 0 {
							if intfna_funcs[ma[1]] == nil {
								intfna_funcs[ma[1]] = make(map[s]bool)
							}
							intfna_funcs[ma[1]][fumas[0]] = true
						}
						interfinhe := regexp.MustCompile("^[_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*[(]([.][_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]+)?").FindStringSubmatch(me)
						if len(interfinhe) > 0 {
							if intfna_funcs[ma[1]] == nil {
								intfna_funcs[ma[1]] = make(map[s]bool)
							}
							intfna_funcs[ma[1]][interfinhe[0]] = true
						}
					}
				}
			}
			//找出所有类型名字
			getalltype := regexp.MustCompile("(?smi)^[ \t]*type\\s+([_a-zA-Z\\p{Han}][_a-zA-Z\\p{Han}0-9]*)\\s+struct[^{]*{([^}]*)}")
			typenames := []s{}
			typename_menb := make(map[s]s)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				mas := getalltype.FindAllStringSubmatch(s(ctt), -1)
				for _, ma := range mas {
					typenames = append(typenames, ma[1])
					member := regexp.MustCompile("(?ism)^\\s*//[^\r\n]*").ReplaceAllString(ma[2], "")
					memberls := strings.Split(member, "\n")
					meli := ""
					for _, me := range memberls {
						me = strs(me)
						if me != "" {
							meli += me + "\n"
						}
					}
					typename_menb[ma[1]] = meli
				}
			}
			//找出所有类型方法
			memberfuncre := "(?smi)^[ \t]*func\\s+[(][^)]*[^_a-zA-Z0-9\\p{Han}]__typename__\\s*[)]\\s*([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]"
			type_funcs := make(map[s]map[s]bool)
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				for _, name := range typenames {
					regex := sra(memberfuncre, "__typename__", name)
					mas := regexp.MustCompile(regex).FindAllStringSubmatch(s(ctt), -1)
					for _, ma := range mas {
						if type_funcs[name] == nil {
							type_funcs[name] = make(map[s]bool)
						}
						type_funcs[name][ma[1]] = true
					}
				}
			}
			//找出所有类型方法
			memberfuncre2 := "(?smi)^[ \t]*func\\s+[(]\\s*__typename__\\s*[)]\\s*([_a-zA-Z\\p{Han}][_a-zA-Z0-9\\p{Han}]*)\\s*[(]"
			for _, en := range ens {
				if ssuf(en.Name(), ".go") == false || ssuf(en.Name(), "_test.go") {
					continue
				}
				fi := dirpath + en.Name()
				ctt := fir(fi)
				for _, name := range typenames {
					regex := sra(memberfuncre2, "__typename__", name)
					mas := regexp.MustCompile(regex).FindAllStringSubmatch(s(ctt), -1)
					for _, ma := range mas {
						if type_funcs[name] == nil {
							type_funcs[name] = make(map[s]bool)
						}
						type_funcs[name][ma[1]] = true
					}
				}
			}
			bs := U1{}
			bs = append(bs, U1("wugointerface接口实现的类型\n")...)
			ifnas := []s{}
			for infna, _ := range intfna_funcs {
				ifnas = append(ifnas, infna)
			}
			sort.Strings(ifnas)
			for _, infna := range ifnas {
				infus := intfna_funcs[infna]
				bs = append(bs, U1(reas('\t', 0)+infna+"\t["+msbjsk(infus)+"]"+"\n")...)
				for ty, tyfs := range type_funcs {
					foundcnt := 0
					delta := 0
					for fn1, _ := range infus {
						if strings.Index(fn1, "(") != -1 {
							fn1 = strr(fn1[:si(fn1, "(")], " \t")
							for fn, _ := range tyfs {
								if fn1 == fn {
									foundcnt += 1
									break
								}
							}
						} else if strings.Index(fn1, ".") == -1 {
							infus1 := intfna_funcs[fn1]
							delta += len(infus1)
							for _, tyfs1 := range type_funcs {
								for fn2, _ := range infus1 {
									if strings.Index(fn2, "(") != -1 {
										fn2 = strr(fn2[:si(fn2, "(")], " \t")
										for fn, _ := range tyfs1 {
											if fn2 == fn {
												foundcnt += 1
												break
											}
										}
									} else if strings.Index(fn2, ".") == -1 {
										infus2 := intfna_funcs[fn2]
										delta += len(infus2)
										for _, tyfs2 := range type_funcs {
											for fn3, _ := range infus1 {
												fn3 = strr(fn3[:si(fn3, "(")], " \t")
												if strings.Index(fn3, "(") != -1 {
													for fn, _ := range tyfs2 {
														if fn3 == fn {
															foundcnt += 1
															break
														}
													}
												} else if strings.Index(fn3, ".") == -1 {
													//infus3 := intfna_funcs[fn3]

												}
											}
										}
									}
								}
							}
						} else {
							// var gopkgpaths []string
							// GetGoAllPackagePaths() {}
						}
					}
					if foundcnt == len(infus) {
						bs = append(bs, U1(reas('\t', 1)+ty+"\t"+msbjsk(tyfs)+"\n")...)
					}
				}
			}
			fiw("wugointerface_"+din+".log", bs)
			pr("处理完毕")
		}
		return
	case "playpcmhex":
		//0x69, 0x6e, 0x66, 0x65, 0x72
		//hhhh
		//69,6e,68
		hexstr := os.Args[2]
		if fie(hexstr) {
			hexstr = s(fir(hexstr))
		}
		var pcm []byte
		if si(hexstr, ",") != -1 {
			ls := ssp(hexstr, ",")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				pcm = append(pcm, u2lez(hI(he))...)
			}
		} else if si(hexstr, " ") != -1 {
			ls := ssp(hexstr, " ")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				pcm = append(pcm, u2lez(hI(he))...)
			}
		} else {
			for i := 0; i+2 < len(hexstr); i += 2 {
				pcm = append(pcm, u2lez(hI(hexstr[i:i+2]))...)
			}
		}
		var SampleRate, ChannelNum, DepthBytes int = 44100, 1, 2
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "ChannelNum=") {
				ChannelNum = sI(arg[len("ChannelNum="):])
			} else if spre(arg, "DepthBytes=") {
				DepthBytes = sI(arg[len("DepthBytes="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		context, _ := oto.NewContext(SampleRate, ChannelNum, DepthBytes, 44100)
		player := context.NewPlayer()
		player.Write(pcm)
		player.Close()
		context.Close()
		if len(save) > 0 {
			snd := wav.NewPCM16Sound(1, SampleRate)
			snd.SetSamples(zPcm(pcm))
			wav.WriteFile(snd, save)
		}
		return
	case "playpcmdec":
		decstr := os.Args[2]
		if fie(decstr) {
			decstr = s(fir(decstr))
		}
		var pcm []byte
		if si(decstr, ",") != -1 {
			ls := ssp(decstr, ",")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				pcm = append(pcm, u2lez(i2(sI(he)))...)
			}
		} else if si(decstr, " ") != -1 {
			ls := ssp(decstr, " ")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				pcm = append(pcm, u2lez(i2(sI(he)))...)
			}
		} else {
			for i := 0; i+2 < len(decstr); i += 2 {
				pcm = append(pcm, u2lez(i2(sI(decstr[i:i+2])))...)
			}
		}
		var SampleRate, ChannelNum, DepthBytes int = 44100, 1, 2
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "ChannelNum=") {
				ChannelNum = sI(arg[len("ChannelNum="):])
			} else if spre(arg, "DepthBytes=") {
				DepthBytes = sI(arg[len("DepthBytes="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		context, _ := oto.NewContext(SampleRate, ChannelNum, DepthBytes, 44100)
		player := context.NewPlayer()
		player.Write(pcm)
		player.Close()
		context.Close()
		if len(save) > 0 {
			snd := wav.NewPCM16Sound(1, SampleRate)
			snd.SetSamples(zPcm(pcm))
			wav.WriteFile(snd, save)
		}
		return
	case "playpcm":
		pcm := fir(os.Args[2])
		var SampleRate, ChannelNum, DepthBytes int = 44100, 1, 2
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "ChannelNum=") {
				ChannelNum = sI(arg[len("ChannelNum="):])
			} else if spre(arg, "DepthBytes=") {
				DepthBytes = sI(arg[len("DepthBytes="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		//fmt.Println("SampleRate, ChannelNum, DepthBytes", SampleRate, ChannelNum, DepthBytes)
		context, err := oto.NewContext(SampleRate, ChannelNum, DepthBytes, 44100)
		if err != nil {
			wpr(err)
			return
		}
		player := context.NewPlayer()
		player.Write(pcm)
		player.Close()
		context.Close()
		if len(save) > 0 {
			snd := wav.NewPCM16Sound(1, SampleRate)
			snd.SetSamples(zPcm(pcm))
			wav.WriteFile(snd, save)
		}
		return
	case "playpcmb64":
		decstr := os.Args[2]
		if fie(decstr) {
			decstr = s(fir(decstr))
		}
		pcm := zdeb64(U1(decstr))
		var SampleRate, ChannelNum, DepthBytes int = 44100, 1, 2
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "ChannelNum=") {
				ChannelNum = sI(arg[len("ChannelNum="):])
			} else if spre(arg, "DepthBytes=") {
				DepthBytes = sI(arg[len("DepthBytes="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		context, _ := oto.NewContext(SampleRate, ChannelNum, DepthBytes, 44100)
		player := context.NewPlayer()
		player.Write(pcm)
		player.Close()
		context.Close()
		if len(save) > 0 {
			snd := wav.NewPCM16Sound(1, SampleRate)
			snd.SetSamples(zPcm(pcm))
			wav.WriteFile(snd, save)
		}
		return
	case "wavfreq":
		wavpath := os.Args[2]
		var threshold float64 = 0.001
		for _, arg := range os.Args {
			if spre(arg, "threshold=") {
				threshold = sf(arg[len("threshold="):])
			}
		}
		snd, _ := wav.ReadSoundFile(wavpath)
		freqs, _ := PcmFreqs(snd.Samples().([]int16), snd.SampleRate(), threshold)
		freqs = FreqsSimilar(freqs)
		fas := ""
		for fn, fa := range freqs {
			fas += Fs(fa.Frequency) + ": " + Fs(fa.Amplitude) + "\n"
			if fn > 32 {
				break
			}
		}
		pr(fas)
		return
	case "wavfilt1freq":
		wavpath := os.Args[2]
		var Q, filtfreq float64 = 1, 50
		var save string
		for _, arg := range os.Args {
			if spre(arg, "filtfreq=") {
				filtfreq = sf(arg[len("filtfreq="):])
			} else if spre(arg, "Q=") {
				Q = sf(arg[len("Q="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		snd, _ := wav.ReadSoundFile(wavpath)

		outpcm := PcmFilt1Freq(snd.Samples().([]int16), snd.SampleRate(), filtfreq, Q)
		if len(save) > 0 {
			snd1 := wav.NewPCM16Sound(1, snd.SampleRate())
			snd1.SetSamples(outpcm)
			wav.WriteFile(snd1, save)
		} else {
			pr(outpcm)
		}
		return
	case "wavfiltfreqrange":
		wavpath := os.Args[2]
		var Q, filtlow, filthi float64 = 1.0, 200.0, 8000.0
		var save string
		for _, arg := range os.Args {
			if spre(arg, "filtlow=") {
				filtlow = sf(arg[len("filtlow="):])
			} else if spre(arg, "filthi=") {
				filthi = sf(arg[len("filthi="):])
			} else if spre(arg, "Q=") {
				Q = sf(arg[len("Q="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		snd, _ := wav.ReadSoundFile(wavpath)
		outpcm := PcmFiltBand(snd.Samples().([]int16), snd.SampleRate(), filtlow, filthi, Q)
		if len(save) > 0 {
			snd1 := wav.NewPCM16Sound(1, snd.SampleRate())
			snd1.SetSamples(outpcm)
			wav.WriteFile(snd1, save)
		} else {
			pr(outpcm)
		}
		return
	case "pcmhexfilt1freq":
		//0x69, 0x6e, 0x66, 0x65, 0x72
		//hhhh
		//69,6e,68
		hexstr := os.Args[2]
		if fie(hexstr) {
			hexstr = s(fir(hexstr))
		}
		var pcm []int16
		if si(hexstr, ",") != -1 {
			ls := ssp(hexstr, ",")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				pcm = append(pcm, i2(hI(he)))
			}
		} else if si(hexstr, " ") != -1 {
			ls := ssp(hexstr, " ")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				pcm = append(pcm, i2(hI(he)))
			}
		} else {
			for i := 0; i+2 < len(hexstr); i += 2 {
				pcm = append(pcm, i2(hI(hexstr[i:i+2])))
			}
		}
		var SampleRate int = 44100
		var filtfreq, Q float64 = 50.0, 1.0
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "filtfreq=") {
				filtfreq = sf(arg[len("filtfreq="):])
			} else if spre(arg, "Q=") {
				Q = sf(arg[len("Q="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		outpcm := PcmFilt1Freq(pcm, SampleRate, filtfreq, Q)
		if len(save) > 0 {
			snd1 := wav.NewPCM16Sound(1, SampleRate)
			snd1.SetSamples(outpcm)
			wav.WriteFile(snd1, save)
		} else {
			pr(outpcm)
		}
		return
	case "pcmdecfilt1freq":
		decstr := os.Args[2]
		if fie(decstr) {
			decstr = s(fir(decstr))
		}
		var pcm []int16
		if si(decstr, ",") != -1 {
			ls := ssp(decstr, ",")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				pcm = append(pcm, i2(sI(he)))
			}
		} else if si(decstr, " ") != -1 {
			ls := ssp(decstr, " ")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				pcm = append(pcm, i2(sI(he)))
			}
		} else {
			for i := 0; i+2 < len(decstr); i += 2 {
				pcm = append(pcm, i2(sI(decstr[i:i+2])))
			}
		}
		var SampleRate int = 44100
		var filtfreq, Q float64 = 50.0, 1.0
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "filtfreq=") {
				filtfreq = sf(arg[len("filtfreq="):])
			} else if spre(arg, "Q=") {
				Q = sf(arg[len("Q="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		outpcm := PcmFilt1Freq(pcm, SampleRate, filtfreq, Q)
		if len(save) > 0 {
			snd1 := wav.NewPCM16Sound(1, SampleRate)
			snd1.SetSamples(outpcm)
			wav.WriteFile(snd1, save)
		} else {
			pr(outpcm)
		}
		return
	case "pcmhexfiltfreqrange":
		//0x69, 0x6e, 0x66, 0x65, 0x72
		//hhhh
		//69,6e,68
		hexstr := os.Args[2]
		if fie(hexstr) {
			hexstr = s(fir(hexstr))
		}
		var pcm []int16
		if si(hexstr, ",") != -1 {
			ls := ssp(hexstr, ",")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				pcm = append(pcm, i2(hI(he)))
			}
		} else if si(hexstr, " ") != -1 {
			ls := ssp(hexstr, " ")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				pcm = append(pcm, i2(hI(he)))
			}
		} else {
			for i := 0; i+2 < len(hexstr); i += 2 {
				pcm = append(pcm, i2(hI(hexstr[i:i+2])))
			}
		}
		var SampleRate int = 44100
		var freqlow, freqhi, Q float64 = 200.0, 8000.0, 1.0
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "freqlow=") {
				freqlow = sf(arg[len("freqlow="):])
			} else if spre(arg, "freqhi=") {
				freqhi = sf(arg[len("freqhi="):])
			} else if spre(arg, "Q=") {
				Q = sf(arg[len("Q="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		outpcm := PcmFiltBand(pcm, SampleRate, freqlow, freqhi, Q)
		if len(save) > 0 {
			snd1 := wav.NewPCM16Sound(1, SampleRate)
			snd1.SetSamples(outpcm)
			wav.WriteFile(snd1, save)
		} else {
			pr(outpcm)
		}
		return
	case "pcmdecfiltfreqrange":
		decstr := os.Args[2]
		if fie(decstr) {
			decstr = s(fir(decstr))
		}
		var pcm []int16
		if si(decstr, ",") != -1 {
			ls := ssp(decstr, ",")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}]")
				he = strl(he, "[{()}]0x")
				pcm = append(pcm, i2(sI(he)))
			}
		} else if si(decstr, " ") != -1 {
			ls := ssp(decstr, " ")
			for _, he := range ls {
				he = strs(he)
				he = strr(he, "[{()}],")
				he = strl(he, "[{()}]0x,")
				pcm = append(pcm, i2(sI(he)))
			}
		} else {
			for i := 0; i+2 < len(decstr); i += 2 {
				pcm = append(pcm, i2(sI(decstr[i:i+2])))
			}
		}
		var SampleRate int = 44100
		var freqlow, freqhi, Q float64 = 200.0, 8000.0, 1.0
		var save string
		for _, arg := range os.Args {
			if spre(arg, "SampleRate=") {
				SampleRate = sI(arg[len("SampleRate="):])
			} else if spre(arg, "freqlow=") {
				freqlow = sf(arg[len("freqlow="):])
			} else if spre(arg, "freqhi=") {
				freqhi = sf(arg[len("freqhi="):])
			} else if spre(arg, "Q=") {
				Q = sf(arg[len("Q="):])
			} else if spre(arg, "save=") {
				save = arg[len("save="):]
			}
		}
		outpcm := PcmFiltBand(pcm, SampleRate, freqlow, freqhi, Q)
		if len(save) > 0 {
			snd1 := wav.NewPCM16Sound(1, SampleRate)
			snd1.SetSamples(outpcm)
			wav.WriteFile(snd1, save)
		} else {
			pr(outpcm)
		}
		return
	case "godirmark":
		var dir string = dicur()
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		dirs := wu.GetDirSubDirName(dir, ".*")
		docnt := 0
		totalcnt := 0
		for _, di := range dirs {
			var fs []string
			wu.GetDirOneFile(di, regexp.MustCompile(".*[.]go$"), &fs)
			if len(fs) > 0 {
				di = strr(di, "/\\")
				dpr("found dir", di)
				if strings.HasSuffix(di, "(go)") == false {
					wu.MoveDir(di, di+"(go)")
					docnt += 1
				}
				totalcnt += 1
			}
		}
		dpr("共标记go源码目录:", docnt, "共有:", totalcnt)
		return
	case "MarkDirByChildPathRegex", "mdbcpr":
		var dir string = dicur()
		if len(os.Args) > 4 {
			dir = os.Args[4]
		}
		dirs := wu.GetDirSubDirName(dir, ".*")
		docnt := 0
		totalcnt := 0
		mark := os.Args[2]
		re := rsr(os.Args[3])
		for _, di := range dirs {
			var fs []string
			wu.GetDirOneFile(di, re, &fs)
			if len(fs) > 0 {
				di = strr(di, "/\\")
				dpr("found dir", di)
				if strings.HasSuffix(di, mark) == false {
					wu.MoveDir(di, di+mark)
					docnt += 1
				}
				totalcnt += 1
			}
		}
		dpr("共标记go源码目录:", docnt, "共有:", totalcnt)
		return
	case "ListDirByChildPathRegex", "ldbcpr":
		var dir string = dicur()
		if len(os.Args) > 3 {
			dir = os.Args[3]
		}
		dirs := wu.GetDirSubDirName(dir, ".*")
		docnt := 0
		totalcnt := 0
		re := rsr(os.Args[2])
		for _, di := range dirs {
			var fs []string
			wu.GetDirOneFile(di, re, &fs)
			if len(fs) > 0 {
				pr(di)
			}
		}
		dpr("共标记go源码目录:", docnt, "共有:", totalcnt)
		return
	case "gozipmark":
		var dir string = dicur()
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		var fs []string
		wu.GetDirAllFile(dir, regexp.MustCompile(".*[.]zip$"), &fs)
		docnt := 0
		totalcnt := 0
		for _, di := range fs {
			if strings.Index(di, "(go).") == -1 {
				files, er := ListZipFiles(di)
				if er != nil {
					dpr("ListZipFiles error:", er)
					continue
				}
				gocnt := 0
				for _, fi := range files {
					if strings.HasSuffix(fi, ".go") {
						gocnt += 1
						break
					}
				}
				if gocnt > 0 {
					docnt += 1
					pr("found zip", di)
					digoz := firpdot(di, "(go).")
					os.Rename(di, digoz)
				}
				totalcnt += 1
			}
		}
		dpr("共标记go zip文件:", docnt, "共处理:", totalcnt, "zip文件共有", len(fs))
		return
	case "https": //wu https port=443 path=file
		port := "443"
		pathm := make(map[string]string)
		for i := 2; i < len(os.Args); i += 1 {
			if strings.HasSuffix(os.Args[i], "port=") {
				port = os.Args[i][len("port="):]
			}
			eqi := si(os.Args[i], "=")
			if eqi != -1 {
				if die(os.Args[i][eqi+1:]) {
					dipath := distd(os.Args[i][eqi+1:])
					pathm[os.Args[i][:eqi]] = dipath
				} else if fie(os.Args[i][eqi+1:]) {
					fipath := fistd(os.Args[i][eqi+1:])
					pathm[os.Args[i][:eqi]] = fipath
				}
			} else {
				if die(os.Args[i]) {
					pathm["/"] = distd(os.Args[i])
				} else if fie(os.Args[i]) {
					pathm[fina(os.Args[i])] = fistd(os.Args[i])
				}
			}
		}
		for path1, path2 := range pathm {
			if spre(path1, "/") == false {
				path1 = "/" + path1
			}
			if len(path1) >= 2 && ssuf(path1, "/") == false {
				path1 += "/"
			}
			if strings.HasSuffix(path2, "/") {
				pr("serve dir", path1, path2)
				http.Handle(path1, http.StripPrefix(path1, http.FileServer(http.Dir(path2))))
			} else if strings.HasSuffix(path2, "/") == false {
				pr("serve file", path2)
				http.HandleFunc(path1, func(w http.ResponseWriter, r *http.Request) {
					if fie(path2) {
						ctttype, _ := GetFileContentType(path2)
						w.Header().Set("Content-Type", ctttype)
						filectt, err := ioutil.ReadFile(path2)
						if err == nil {
							w.Write(filectt)
						} else {
							w.Write([]byte("File is not found!"))
						}
					} else {
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						w.Write(U1(path2))
					}
				})
			}
		}
		lif, life := os.OpenFile("HttpsLineSaved.txt", os.O_CREATE|os.O_WRONLY, 0666)
		if life == nil {
			lif.Seek(0, os.SEEK_END)
			http.HandleFunc("/linesave", func(w http.ResponseWriter, r *http.Request) {
				line := RequestGetParam(r, "line")
				if len(line) > 0 {
					line = strings.Replace(line, "\n", "\\n", -1)
					lif.Write([]byte(line))
					lif.Write([]byte("\n"))
					w.Write([]byte("OK"))
				} else {
					w.Write([]byte("Not found name line at request"))
				}
			})
		} else {
			pr("open HttpsLineSaved.txt fail", life)
		}
		HandleUpload()

		s := &http.Server{
			Addr: ":" + port,
			//Handler:        &MyHandler{},
			ReadTimeout:    3600 * time.Second,
			WriteTimeout:   3600 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
		pr("https server start port", port)
		if fie("httpscer") == false {
			fiw("httpscer", httpscer)
		}
		if fie("httpskey") == false {
			fiw("httpskey", httpskey)
		}
		log.Fatal(s.ListenAndServeTLS(`httpscer`, `httpskey`))
		return
	case "http": //wu http  port=80 path=file
		port := "80"
		pathm := make(map[string]string)
		for i := 2; i < len(os.Args); i += 1 {
			if strings.HasSuffix(os.Args[i], "port=") {
				port = os.Args[i][len("port="):]
			}
			eqi := si(os.Args[i], "=")
			if eqi != -1 {
				if die(os.Args[i][eqi+1:]) {
					dipath := distd(os.Args[i][eqi+1:])
					pathm[os.Args[i][:eqi]] = dipath
				} else if fie(os.Args[i][eqi+1:]) {
					fipath := fistd(os.Args[i][eqi+1:])
					pathm[os.Args[i][:eqi]] = fipath
				}
			} else {
				if die(os.Args[i]) {
					pathm["/"] = distd(os.Args[i])
				} else if fie(os.Args[i]) {
					pathm[fina(os.Args[i])] = fistd(os.Args[i])
				}
			}
		}
		for path1, path2 := range pathm {
			if spre(path1, "/") == false {
				path1 = "/" + path1
			}
			if len(path1) >= 2 && ssuf(path1, "/") == false {
				path1 += "/"
			}
			if strings.HasSuffix(path2, "/") {
				http.Handle(path1, http.StripPrefix(path1, http.FileServer(http.Dir(path2))))
			} else if strings.HasSuffix(path2, "/") {
				http.HandleFunc(path1, func(w http.ResponseWriter, r *http.Request) {
					if fie(path2) {
						ctttype, _ := GetFileContentType(path2)
						w.Header().Set("Content-Type", ctttype)
						filectt, err := ioutil.ReadFile(path2)
						if err == nil {
							w.Write(filectt)
						} else {
							w.Write([]byte("File is not found!"))
						}
					} else {
						w.Header().Set("Content-Type", "text/html; charset=utf-8")
						w.Write(U1(path2))
					}
				})
			}
		}
		lif, life := os.OpenFile("HttpLineSaved.txt", os.O_CREATE|os.O_WRONLY, 0666)
		if life == nil {
			lif.Seek(0, os.SEEK_END)
			http.HandleFunc("/linesave", func(w http.ResponseWriter, r *http.Request) {
				line := RequestGetParam(r, "line")
				if len(line) > 0 {
					line = strings.Replace(line, "\n", "\\n", -1)
					lif.Write([]byte(line))
					lif.Write([]byte("\n"))
					w.Write([]byte("OK"))
				} else {
					w.Write(U1("Not found name line at request"))
				}
			})
		} else {
			pr("open HttpLineSaved.txt fail", life)
		}
		HandleUpload()
		s := &http.Server{
			Addr: ":" + port,
			//Handler:        &MyHandler{},
			ReadTimeout:    3600 * time.Second,
			WriteTimeout:   3600 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
		pr("http server start port", port)
		log.Fatal(s.ListenAndServe())
		return
	case "filesha1cmp":
		filesha1cmp(os.Args[2], os.Args[3])
		return
	case "dircmp":
		dircmp(os.Args[2], os.Args[3])
		return
	}
	for i := 0; i < len(os.Args); i += 1 {
		arg := os.Args[i]
		if strings.Index(os.Args[i], "==") != -1 {
			panic("parameter have == error")
		}
		if arg == "version" {
			return
		} else if spre(arg, "--source=") {
			if src == "" {
				src = wu.StdDir(arg[len("--source="):])
			} else {
				srcs = append(srcs, wu.StdDir(arg[len("-s="):]))
			}
		} else if spre(arg, "--target=") {
			if tar == "" {
				tar = wu.StdDir(arg[len("--target="):])
			} else {
				tars = append(tars, wu.StdDir(arg[len("--target="):]))
			}
		} else if spre(arg, "-s=") {
			if src == "" {
				src = wu.StdDir(arg[len("-s="):])
			} else {
				srcs = append(srcs, wu.StdDir(arg[len("-s="):]))
			}
		} else if spre(arg, "-t=") {
			if tar == "" {
				tar = wu.StdDir(arg[len("-t="):])
			} else {
				tars = append(tars, wu.StdDir(arg[len("--target="):]))
			}
		} else if spre(arg, "s=") {
			if src == "" {
				src = wu.StdDir(arg[len("s="):])
			} else {
				srcs = append(srcs, wu.StdDir(arg[len("s="):]))
			}
		} else if spre(arg, "t=") {
			if tar == "" {
				tar = wu.StdDir(arg[len("t="):])
			} else {
				tars = append(tars, wu.StdDir(arg[len("t="):]))
			}
		} else if arg == "bk" {
			cleantarget = true
			cttcmp = true
		} else if spre(arg, "--bimerge=") {
			bimerge = wu.ToBool(arg[len("--bimerge="):])
		} else if spre(arg, "-bm=") {
			bimerge = wu.ToBool(arg[len("-bm="):])
		} else if arg == "-bm=" {
			bimerge = true
		} else if spre(arg, "--cleantarget=") {
			cleantarget = wu.ToBool(arg[len("--cleantarget="):])
		} else if spre(arg, "-ct=") {
			cleantarget = wu.ToBool(arg[len("-ct="):])
		} else if arg == "-ct" {
			cleantarget = true
		} else if spre(arg, "--cttcmp=") {
			cttcmp = wu.ToBool(arg[len("--cttcmp="):])
		} else if spre(arg, "-cc=") {
			cttcmp = wu.ToBool(arg[len("-cc="):])
		} else if arg == "-cc" {
			cttcmp = true
		} else if spre(arg, "--sha1check=") {
			sha1check = wu.ToBool(arg[len("--sha1check="):])
		} else if spre(arg, "-sc=") {
			sha1check = wu.ToBool(arg[len("-sc="):])
		} else if arg == "-sc" {
			sha1check = true
		} else if spre(arg, "--sha1spwd=") {
			if sha1spwd == "" {
				sha1spwd = arg[len("--sha1spwd="):]
			} else {
				sha1spwd2 = append(sha1spwd2, arg[len("--sha1spwd="):])
			}
		} else if spre(arg, "sha1spwd=") {
			if sha1spwd == "" {
				sha1spwd = arg[len("sha1spwd="):]
			} else {
				sha1spwd2 = append(sha1spwd2, arg[len("--sha1spwd="):])
			}
		} else if spre(arg, "-sp=") {
			if sha1spwd == "" {
				sha1spwd = arg[len("-sp="):]
			} else {
				sha1spwd2 = append(sha1spwd2, arg[len("-sp="):])
			}
		} else if spre(arg, "--sha1spwd") {
			sha1spwdb, _ := terminal.ReadPassword(int(os.Stdin.Fd()))
			if sha1spwd == "" {
				sha1spwd = string(sha1spwdb)
			} else {
				sha1spwd2 = append(sha1spwd2, string(sha1spwdb))
			}
		} else if spre(arg, "sha1spwd") {
			sha1spwdb, _ := terminal.ReadPassword(int(os.Stdin.Fd()))
			if sha1spwd == "" {
				sha1spwd = string(sha1spwdb)
			} else {
				sha1spwd2 = append(sha1spwd2, string(sha1spwdb))
			}
		} else if spre(arg, "-sp") {
			sha1spwdb, _ := terminal.ReadPassword(int(os.Stdin.Fd()))
			sha1spwd = string(sha1spwdb)
		} else if arg == "hashdir" {
			hashdir = wu.StdDir(os.Args[i+1])
			i += 1
		} else if arg == "dicsm" {
			dir1 := wu.StdDir(os.Args[i+1])
			dir2 := wu.StdDir(os.Args[i+2])
			fmt.Println(s(dicmpr(dir1, dir2)))
			return
		} else if arg == "DirCompare" || arg == "dicmp" { //fast and full;
			dir1 := wu.StdDir(os.Args[i+1])
			dir2 := wu.StdDir(os.Args[i+2])
			fmt.Println(s(dicmphar(dir1, dir2, 1)))
			return
		} else if arg == "dich" {
			dir1 := wu.StdDir(os.Args[i+1])
			dir2 := wu.StdDir(os.Args[i+2])
			fmt.Println(s(dicmphaonlyr(dir1, dir2)))
			return
		} else if arg == "dich" {
			dir1 := wu.StdDir(os.Args[i+1])
			dir2 := wu.StdDir(os.Args[i+2])
			fmt.Println(s(dicmpr(dir1, dir2)))
			return
		} else if spre(arg, "--hashdir=") {
			hashdir = wu.StdDir(arg[len("--hashdir="):])
		} else if spre(arg, "hashdir=") {
			hashdir = wu.StdDir(arg[len("hashdir="):])
		} else if spre(arg, "hashsame=") {
			fpa := arg[len("hashsame="):]
			lis := ssp(s(fir(fpa)), "\n")
			hafis := make(map[s][]s)
			for _, li := range lis {
				tbs := ssp(li, "\t")
				if len(tbs) >= 2 {
					hafis[tbs[1]] = append(hafis[tbs[1]], tbs[0])
				}
			}
			var files [][]s
			var fisizss []i8
			var fisizs []i8
			for _, v := range hafis {
				if len(v) > 1 {
					siz := fisi(v[0])
					fisizs = append(fisizs, siz)
					fisizss = append(fisizss, siz*i8(len(v)))
					files = append(files, v)
				}
			}
			var fi []s
			var fis i8
			qsn[i8](dcmp, func(p I) {
				fi = files[p]
				fis = fisizs[p]
			}, func(p, j I) {
				files[p] = files[j]
				fisizs[p] = fisizs[j]
			}, func(p I) {
				files[p] = fi
				fisizs[p] = fis
			}, fisizss, 0, len(fisizss)-1)
			ff := opennewf(fpa + ".same")
			for i, fi := range files {
				ff.Write([]byte(ds(fisizss[i]) + "\t" + ds(fisizs[i]) + "\t" + sjoin(fi, ";") + "\n"))
			}
			ff.Close()
			return
		} else if spre(arg, "--sha1sfile=") {
			sha1sfile = arg[len("--sha1sfile="):]
		} else if spre(arg, "sha1sfile=") {
			sha1sfile = arg[len("sha1sfile="):]
		} else if spre(arg, "--cleandir=") {
			cleandir = wu.StdDir(arg[len("--cleandir="):])
		} else if spre(arg, "-cd=") {
			cleandir = wu.StdDir(arg[len("-cd="):])
		} else if spre(arg, "--srcaesfile=") {
			srcaesfile = arg[len("--srcaesfile="):]
		} else if spre(arg, "--taraesfile=") {
			taraesfile = arg[len("--taraesfile="):]
		} else if spre(arg, "--overwritenewer=") {
			overwritenewer = wu.ToBool(arg[len("--overwritenewer="):])
		} else if spre(arg, "-on=") {
			overwritenewer = wu.ToBool(arg[len("-on="):])
		} else if arg == "-on" {
			overwritenewer = true
		} else if spre(arg, "--verifydir=") {
			verifydir = wu.StdDir(arg[len("--verifydir="):])
		} else if spre(arg, "-vd=") {
			verifydir = wu.StdDir(arg[len("-vd="):])
		} else if spre(arg, "--monitor=") {
			monitor = wu.ToBool(arg[len("-monitor="):])
		} else if spre(arg, "-mon=") {
			monitor = wu.ToBool(arg[len("-mon="):])
		} else if arg == "rvpkg" {
			rvpkg = true
		} else if arg == "-mon" {
			monitor = true
		} else if spre(arg, "--comparesha1sfile=") {
			comparesha1sfile = append(comparesha1sfile, arg[len("--comparesha1sfile="):])
		} else if spre(arg, "-cs=") {
			comparesha1sfile = append(comparesha1sfile, arg[len("-cs="):])
		} else if spre(arg, "--findsamesha1files=") {
			findsamesha1files = append(findsamesha1files, arg[len("--findsamesha1files="):])
		} else if spre(arg, "-fss=") {
			findsamesha1files = append(findsamesha1files, arg[len("-fss="):])
		} else if spre(arg, "--cleandirtest=") {
			cleandirtest = wu.StdDir(arg[len("--cleandirtest="):])
		} else if spre(arg, "-cdt=") {
			cleandirtest = wu.StdDir(arg[len("-cdt="):])
		} else if spre(arg, "--showparam=") {
			showparam = wu.ToBool(arg[len("--showparam="):])
		} else if spre(arg, "--showdetail=") {
			showparam = wu.ToBool(arg[len("--showdetail="):])
		} else if spre(arg, "--nowubkf=") {
			nowubkf = wu.ToBool(arg[len("--nowubkf="):])
		} else if spre(arg, "-nb=") {
			nowubkf = wu.ToBool(arg[len("-nb="):])
		} else if arg == "-nb" {
			nowubkf = true
		} else if spre(arg, "--copyoutdir=") {
			copyoutdir = wu.StdDir(arg[len("--copyoutdir="):])
		} else if spre(arg, "-co=") {
			copyoutdir = wu.StdDir(arg[len("-co="):])
		} else if arg == "dirname2filenamedir" {
			if die(os.Args[i+1]) {
				dirname2filenamedir = wu.StdDir(os.Args[i+1])
				i += 1
			} else {
				dirname2filenamedir = dicur()
			}
		} else if arg == "dn2fn" {
			if die(os.Args[i+1]) {
				dirname2filenamedir = wu.StdDir(os.Args[i+1])
				i += 1
			} else {
				dirname2filenamedir = dicur()
			}
		} else if arg == "moveoutdir" {
			if fie(os.Args[i+1]) {
				E("移动到目标目录是一个文件路径")
			}
			moveoutdir = wu.StdDir(os.Args[i+1])
			i += 1
		} else if arg == "mo" {
			if fie(os.Args[i+1]) {
				E("移动到目标目录是一个文件路径")
			}
			moveoutdir = wu.StdDir(os.Args[i+1])
			i += 1
		} else if arg == "dn2fn" {
			if die(os.Args[i+1]) {
				moveoutdir = wu.StdDir(os.Args[i+1])
				i += 1
			}
		} else if arg == "copyout" {
			if fie(os.Args[i+1]) {
				E("输出路径已经存在文件")
			}
			copyoutdir = wu.StdDir(os.Args[i+1])
			i += 1
		} else if arg == "co" {
			if fie(os.Args[i+1]) {
				E("输出路径已经存在文件")
			}
			copyoutdir = wu.StdDir(os.Args[i+1])
			i += 1
		} else if spre(arg, "--searchdir=") {
			searchdir = wu.StdDir(arg[len("--searchdir="):])
		} else if spre(arg, "-sd=") {
			searchdir = wu.StdDir(arg[len("-sd="):])
		} else if spre(arg, "--sort=") {
			sortp = sI(arg[len("--sort="):])
		} else if spre(arg, "sor=") {
			sortp = sI(arg[len("sor="):])
		} else if spre(arg, "sort=") {
			sortp = sI(arg[len("sort="):])
		} else if spre(arg, "sortbysize") {
			sortp = 1
		} else if spre(arg, "sortbytime") {
			sortp = 2
		} else if spre(arg, "sortbyname") {
			sortp = 3
		} else if spre(arg, "--size=") || spre(arg, "size=") || spre(arg, "-b=") {
			sizels := strings.Split(arg[si(arg, "=")+1:], ",")
			if len(sizels) >= 1 {
				if sizels[0] != "" {
					sizemin = wu.Int64FromStr(sizels[0])
				}
				if len(sizels) >= 2 && sizels[1] != "" {
					sizemax = wu.Int64FromStr(sizels[1])
				}
			}
		} else if spre(arg, "--time=") || spre(arg, "time=") || spre(arg, "--date=") || spre(arg, "-date=") || spre(arg, "d=") || spre(arg, "-d=") {
			timels := strings.Split(arg[si(arg, "=")+1:], ",")
			if len(timels) >= 1 {
				if timels[0] != "" {
					if timels[0] == "now" {
						timemin = time.Now()
					} else if len(timels[0]) > 0 && timels[0][0] == '-' && timels[0][len(timels[0])-1] == 'd' { //day
						timemin = time.Now().Add(sdur(timels[0]) * 24 * 3600 * time.Second)
					} else if len(timels[0]) > 0 && timels[0][0] == '-' && timels[0][len(timels[0])-1] == 'h' { //hour
						timemin = time.Now().Add(sdur(timels[0]) * 3600 * time.Second)
					} else if len(timels[0]) > 0 && timels[0][0] == '-' && timels[0][len(timels[0])-1] == 'm' { //minute
						timemin = time.Now().Add(sdur(timels[0]) * 60 * time.Second)
					} else if len(timels[0]) > 0 && timels[0][0] == '-' && timels[0][len(timels[0])-1] == 'M' { //month
						timemin = time.Now().Add(sdur(timels[0]) * 30 * 24 * time.Hour)
					} else if len(timels[0]) > 0 && timels[0][0] == '-' && timels[0][len(timels[0])-1] == 's' {
						timemin = time.Now().Add(sdur(timels[0]) * time.Second)
					} else {
						timemin = wu.TimeFromIsoTime(timels[0])
					}
				}
				if len(timels) >= 2 {
					if timels[1] != "" {
						if timels[1] == "now" {
							timemax = time.Now()
						} else {
							timemax = wu.TimeFromIsoTime(timels[1])
						}
					}
				}
			}
		} else if spre(arg, "--pathregex=") {
			pathregex = arg[len("--pathregex="):]
		} else if spre(arg, "-pr=") {
			pathregex = arg[len("-pr="):]
		} else if spre(arg, "--nameregex=") {
			nameregex = arg[len("--nameregex="):]
		} else if spre(arg, "-nr=") {
			nameregex = arg[len("-nr="):]
		} else if spre(arg, "nr=") {
			nameregex = arg[len("nr="):]
		} else if spre(arg, "--pathexclregex=") {
			pathexclregex = arg[len("--pathexclregex="):]
		} else if spre(arg, "per=") {
			pathexclregex = arg[len("per="):]
		} else if spre(arg, "--contentregex=") {
			contentregex = arg[len("--contentregex="):]
		} else if spre(arg, "-cr=") {
			contentregex = arg[len("-cr="):]
		} else if spre(arg, "--findfile=") {
			ff = sb(arg[len("--findfile="):])
			if ff {
				fd = false
			}
		} else if spre(arg, "-ff=") {
			ff = sb(arg[len("-ff="):])
			if ff {
				fd = false
			}
		} else if arg == "-ff" {
			ff = true
			fd = false
		} else if spre(arg, "ff=") {
			ff = sb(arg[len("ff="):])
			if ff {
				fd = false
			}
		} else if arg == "ff" {
			ff = true
			fd = false
		} else if spre(arg, "--finddir=") {
			fd = sb(arg[len("--finddir="):])
			if fd {
				ff = false
			}
		} else if spre(arg, "-fd=") {
			fd = sb(arg[len("-fd="):])
			if fd {
				ff = false
			}
		} else if arg == "-fd" {
			fd = true
			ff = false
		} else if spre(arg, "fd=") {
			fd = sb(arg[len("fd="):])
			if fd {
				ff = false
			}
		} else if arg == "fd" {
			fd = true
			ff = false
		} else if spre(arg, "copyoutdir=") {
			copyoutdir = wu.StdDir(arg[len("copyoutdir="):])
		} else if spre(arg, "co=") {
			copyoutdir = wu.StdDir(arg[len("co="):])
		} else if spre(arg, "searchdir=") {
			searchdir = wu.StdDir(paa(arg[len("searchdir="):]))
		} else if spre(arg, "sd=") {
			searchdir = wu.StdDir(paa(arg[len("sd="):]))
		} else if spre(arg, "size=") {
			sizels := strings.Split(arg[len("size="):], ",")
			if len(sizels) == 2 {
				if sizels[0] != "" {
					sizemin = wu.Int64FromStr(sizels[0])
				}
				if sizels[1] != "" {
					sizemax = wu.Int64FromStr(sizels[1])
				}
			}
		} else if spre(arg, "b=") {
			sizels := strings.Split(arg[len("b="):], ",")
			if len(sizels) == 2 {
				if sizels[0] != "" {
					sizemin = wu.Int64FromStr(sizels[0])
				}
				if sizels[1] != "" {
					sizemax = wu.Int64FromStr(sizels[1])
				}
			}
		} else if spre(arg, "time=") {
			timels := strings.Split(arg[len("time="):], ",")
			if len(timels) == 2 {
				if timels[0] != "" {
					if timels[0] == "now" {
						timemin = time.Now()
					} else {
						timemin = wu.TimeFromIsoTime(timels[0])
					}
				}
				if timels[1] != "" {
					if timels[1] == "now" {
						timemax = time.Now()
					} else {
						timemax = wu.TimeFromIsoTime(timels[1])
					}
				}
			}
		} else if spre(arg, "d=") {
			timels := strings.Split(arg[len("-d="):], ",")
			if len(timels) == 2 {
				if timels[0] != "" {
					timemin = wu.TimeFromIsoTime(timels[0])
				}
				if timels[1] != "" {
					timemax = wu.TimeFromIsoTime(timels[1])
				}
			}
		} else if spre(arg, "pathregex=") {
			pathregex = arg[len("pathregex="):]
		} else if spre(arg, "pr=") {
			pathregex = arg[len("pr="):]
		} else if spre(arg, "pathexclregex=") {
			pathexclregex = arg[len("pathexclregex="):]
		} else if spre(arg, "per=") {
			pathexclregex = arg[len("per="):]
		} else if spre(arg, "contentregex=") {
			contentregex = arg[len("contentregex="):]
		} else if spre(arg, "cr=") {
			contentregex = arg[len("cr="):]
		} else if spre(arg, "--depth=") {
			depth = sd(arg[len("--depth="):])
		} else if spre(arg, "-depth=") {
			depth = sd(arg[len("-depth="):])
		} else if spre(arg, "depth=") {
			depth = sd(arg[len("depth="):])
		} else if spre(arg, "--extractprefix=") {
			extractprefix = arg[len("--extractprefix="):]
		} else if spre(arg, "-ep=") {
			extractprefix = arg[len("-ep="):]
		} else if spre(arg, "--cleanwubkf=") {
			cleanwubkf = wu.StdDir(arg[len("--cleanwubkf="):])
		} else if spre(arg, "-cbf=") {
			cleanwubkf = wu.StdDir(arg[len("-cbf="):])
		} else if spre(arg, "--cleanbylist=") {
			cleanbylist = wu.StdFilePath(arg[len("--cleanbylist="):])
		} else if spre(arg, "-cbl=") {
			cleanbylist = wu.StdFilePath(arg[len("-cbl="):])
		} else if spre(arg, "--timeloop=") {
			timeloop = wu.A2i64(arg[len("--timeloop="):])
		} else if spre(arg, "-tl=") {
			timeloop = wu.A2i64(arg[len("-tl="):])
		} else if spre(arg, "--compressfile=") {
			compressfile = wu.StdFilePath(arg[len("--compressfile="):])
		} else if spre(arg, "-cf=") {
			compressfile = wu.StdFilePath(arg[len("-cf="):])
		} else if spre(arg, "--compressdir=") {
			compressdir = wu.StdDir(arg[len("--compressdir="):])
		} else if spre(arg, "-cd=") {
			compressdir = wu.StdDir(arg[len("-cd="):])
		} else if spre(arg, "--exclsrcpaths=") {
			exclsrcpaths = append(exclsrcpaths, arg[len("--exclsrcpaths="):])
		} else if spre(arg, "-esp=") {
			exclsrcpaths = append(exclsrcpaths, arg[len("-esp="):])
		} else if spre(arg, "--targetfiles=") {
			targetfiles = wu.StdFilePath(arg[len("--targetfiles="):])
		} else if spre(arg, "-tf=") {
			targetfiles = wu.StdFilePath(arg[len("-tf="):])
		} else if spre(arg, "--sourefiles=") {
			sourefiles = wu.StdFilePath(arg[len("--sourefiles="):])
		} else if spre(arg, "-sf=") {
			sourefiles = wu.StdFilePath(arg[len("-sf="):])
		} else if spre(arg, "--modtimeonly=") {
			modtimeonly = wu.ToBool(arg[len("--modtimeonly="):])
		} else if spre(arg, "-mto=") {
			modtimeonly = wu.ToBool(arg[len("-mto="):])
		} else if arg == "-mto" {
			modtimeonly = true
		} else if arg == "erase" {
			if i+1 < len(os.Args) {
				erasedir = wu.StdDir(os.Args[i+1])
				i += 1
			}
		} else if arg == "cptask" || arg == "cpt" {
			if i+2 < len(os.Args) {
				cpsrc = wu.StdPath(os.Args[i+1])
				cptar = wu.StdPath(os.Args[i+2])

				rt := time.Now()
				cnt := 0
				cntfound := 0
				var pathregexre, contentregexre *regexp.Regexp
				if pathregex != "" {
					pathregexre = regexp.MustCompile(pathregex)
				}
				if contentregex != "" {
					contentregexre = regexp.MustCompile(contentregex)
				}
				if wu.IsFile(cpsrc) {
					oldok := wu.BackupFilesTaskRead(fidi(cpsrc))
					wu.BackupFileTask(cpsrc, cptar, oldok[""], fidi(cpsrc))
					cntfound += 1
					pr("删除任务记录:", os.Remove(fidi(cpsrc)+".wucpt"))
				} else {
					oldok := wu.BackupFilesTaskRead(cpsrc)
					CopyDirTask(distd(cpsrc), distd(cpsrc), distd(cptar), timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, contentregexre, oldok)
					pr("删除任务记录:", os.Remove(distd(cpsrc)+".wucpt"))
				}
				pr("Copy task OK. count", cntfound)
				return
			}
		} else if arg == "fiprefixmaxlen" || arg == "fipm" { //prefix max length
			//wu prefixmaxlen "\t" file
			prestr := sra(os.Args[i+1], "\\t", "\t")
			file := os.Args[i+2]
			ctt := fir(file)
			lis := ssp(ctt, "\n")
			maxlen := 0
			for _, li := range lis {
				p := 0
				maxlentmp := 0
				for p+len(prestr) <= len(li) && li[p:p+len(prestr)] == prestr {
					maxlentmp += 1
					p += len(prestr)
				}
				if maxlentmp > maxlen {
					maxlen = maxlentmp
				}
			}
			pr("完毕,maxlen", maxlen)
			return
		} else if arg == "filinemaxlen" || arg == "film" { //prefix max length
			//wu prefixmaxlen "\t" file
			file := os.Args[i+1]
			ctt := fir(file)
			lis := ssp(ctt, "\n")
			maxlen := 0
			for _, li := range lis {
				li = str(li, "\r")
				maxlentmp := len(li)
				if maxlentmp > maxlen {
					maxlen = maxlentmp
				}
			}
			pr("完毕,maxlen", maxlen)
			return
		} else if arg == "mvls" {
			fils := wu.StdPath(os.Args[i+1])
			if fie(fils) == false {
				dpr("file not exist:", fils)
				return
			}
			rt := wu.AbsDir(os.Args[i+2])
			tar := wu.AbsDir(os.Args[i+3])
			opt := ""
			if len(os.Args) >= 6 {
				opt = os.Args[i+4]
			}
			ctt := fir(fils)
			ls := zsp(ctt, "\n")
			osh := U1{}
			for _, li := range ls {
				pa := s(li)
				pa = trs(pa)
				if spre(pa, rt) {
					st, ste := os.Stat(pa)
					if ste == nil {
						if st.IsDir() {
							if opt == "osh" { //output linux sh
								osh = append(osh, U1("mkdir -p \""+padi(tar+pa[len(rt):])+"\"\nmv \""+pa+"\" \""+tar+pa[len(rt):]+"\"\n")...)
							} else {
								wu.MoveDir(pa, tar+pa[len(rt):])
							}
						} else {
							if opt == "osh" { //output linux sh
								osh = append(osh, U1("mkdir -p \""+padi(tar+pa[len(rt):])+"\"\nmv \""+pa+"\" \""+tar+pa[len(rt):]+"\"\n")...)
							} else {
								wu.MoveFile(pa, tar+pa[len(rt):])
							}
						}
					} else {
						wpr("not found path", pa, ste)
					}
				} else {
					wpr("skip root not same path", pa, "root", rt)
				}
			}
			if len(osh) != 0 {
				dpr("wwrite mv sh to wuoutosh.sh")
				fiw("wuoutosh.sh", osh)
			}
			return
		} else if arg == "cat" {
			if i+1 < len(os.Args) {
				catpath = wu.StdPath(os.Args[i+1])
				i += 1
				cat = "true"
			}
		} else if arg == "mkdir" || arg == "md" {
			for _, dir := range os.Args[2:] {
				if fie(dir) {
					fmt.Println("解析Tab开头树型目录文件并建立目录:", dir)
					lis := rss("\n", fis(dir))
					sepc := ' '
					for _, li := range lis {
						if len(li) > 0 {
							if li[0] == ' ' {
								sepc = ' '
								break
							} else if li[0] == '\t' {
								sepc = '\t'
								break
							}
						}
					}
					curdir := []string{}
					layern := 0
					for _, li := range lis {
						li = strings.TrimRight(li, " \t\r\n")
						if li == "" {
							continue
						}
						if len(curdir) == 0 {
							curdir = append(curdir, strs(li))
							layern = precnt(li, sepc)
							os.MkdirAll(sj("/", curdir...), 0666)
							continue
						} else {
							ln := precnt(li, sepc)
							fmt.Println("layer", ln)
							if layern < ln {
								curdir = append(curdir, strs(li))
								os.MkdirAll(sj("/", curdir...), 0666)
								layern = ln
								continue
							} else {
								prepath := []string{}
								for dsn, na := range curdir {
									if dsn < ln {
										if na != "" {
											prepath = append(prepath, na)
										}
									} else {
										break
									}
								}
								fmt.Println("prepath", prepath)
								prepath = append(prepath, strs(li))
								os.MkdirAll(sj("/", prepath...), 0666)
								curdir = prepath
								layern = ln
								continue
							}
						}
					}
				} else {
					path := wu.StdPath(dir)
					os.MkdirAll(path, 0666)
				}
			}
			return
		} else if arg == "mkfile" || arg == "mf" {
			for _, file := range os.Args[2:] {
				path := wu.StdPath(file)
				fiw(path, nil)
			}
			return
		} else if arg == "ml" {
			os.MkdirAll(padi(os.Args[i+2]), 0666)
			spa := paa(os.Args[i+1])
			tpa := paa(os.Args[i+2])
			if tpa != spa {
				dpr("make link", "source", spa, "target", paa(os.Args[i+2]))
				os.RemoveAll(os.Args[i+2])
				if runtime.GOOS != "windows" {
					if pae(spa) {
						cmd := exec.Command("ln", "-s", pastd(spa), pastd(os.Args[i+2]))
						ot, _ := cmd.Output()
						dpr(s(ot))
					} else {
						dpr("source not exist path", spa)
					}
				} else {
					if pae(spa) {
						if fie(spa) {
							cmd := exec.Command("cmd", "/c", "mklink", pastd(os.Args[i+2]), pastd(spa))
							cmd.Run()
							ot, _ := cmd.Output()
							dpr(s(ot))
						} else {
							cmd := exec.Command("cmd", "/c", "mklink", "/D", pastd(os.Args[i+2]), pastd(spa))
							cmd.Run()
							ot, _ := cmd.Output()
							dpr(s(ot))
						}
					} else {
						dpr("source not exist path", spa)
					}
					//wu.MakeWindowsLnk(os.Args[i+2], os.Args[i+1])
				}
			} else {
				dpr("make link source target same", spa)
			}
			return
		} else if arg == "msl" || arg == "mslf" {
			bforce := false
			if arg == "mslf" {
				bforce = true
			}
			os.MkdirAll(padi(os.Args[i+2]), 0666)
			spart := paa(os.Args[i+1])
			tpart := paa(os.Args[i+2])
			if tpart != spart {
				dpr("make source subdir link", "source", spart, "target", tpart)
				es := dird(spart)
				for _, e := range es {
					if e.Name() == "." || e.Name() == ".." || e.Name() == "" {
						continue
					}
					spa := spart + e.Name()
					tpa := tpart + e.Name()
					if bforce {
						os.RemoveAll(tpa)
					}
					if pae(tpa) {
						continue
					}
					if runtime.GOOS != "windows" {
						if pae(spa) {
							cmd := exec.Command("ln", "-s", pastd(spa), pastd(tpa))
							ot, _ := cmd.Output()
							wpr(s(ot))
						} else {
							wpr("source not exist path", spa)
						}
					} else {
						if pae(spa) {
							if fie(spa) {
								cmd := exec.Command("cmd", "/c", "mklink", pastd(tpa), pastd(spa))
								cmd.Run()
								ot, _ := cmd.Output()
								wpr(s(ot))
							} else {
								cmd := exec.Command("cmd", "/c", "mklink", "/D", pastd(tpa), pastd(spa))
								cmd.Run()
								ot, _ := cmd.Output()
								wpr(s(ot))
							}
						} else {
							wpr("source not exist path", spa)
						}
						//wu.MakeWindowsLnk(tpa, os.Args[i+1])
					}
				}

			} else {
				wpr("make subdir link source target same", spart)
			}
			return
		} else if arg == "del" {
			if i+1 < len(os.Args) {
				delpath = wu.StdPath(os.Args[i+1])
				i += 1
				del = "true"
			}
		} else if arg == "cmp" {
			save := ""
			paths := []s{}
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "save=") {
					save = os.Args[i][len("save="):]
				} else {
					paths = append(paths, os.Args[i])
				}
			}
			wu.CmpPathHash(paths[0], paths[1], save)
			return
		} else if arg == "get" {
			get = "true"

			for i = i + 1; i < len(os.Args); i += 1 {
				if os.Args[i] == "az" {
					rvpkg = true
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
					} else if fie(os.Args[i]) {
						lis := ssp(s(fir(os.Args[i])), "\n")
						for _, li := range lis {
							li = strs(li)
							if shp(li, "github.com") {
								getlinks = append(getlinks, li)
							}
						}
					} else {
						getlinks = append(getlinks, os.Args[i])
					}
				}
			}
			//getlinks = os.Args[i:]
			i = len(os.Args)
		} else if arg == "getse" { //get and skip exist
			get = "true"
			gopath := os.Getenv("GOPATH")
			for i = i + 1; i < len(os.Args); i += 1 {
				if os.Args[i] == "az" {
					rvpkg = true
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
						dpr("check exist old:", gopath+"/src/"+getlinks[len(getlinks)-1])
						if die(gopath + "/src/" + getlinks[len(getlinks)-1]) {
							getlinks = getlinks[:len(getlinks)-1]
						}
					} else if fie(os.Args[i]) {
						lis := ssp(s(fir(os.Args[i])), "\n")
						for _, li := range lis {
							li = strs(li)
							if shp(li, "github.com") {
								getlinks = append(getlinks, li)
								dpr("check exist old:", gopath+"/src/"+getlinks[len(getlinks)-1])
								if die(gopath + "/src/" + getlinks[len(getlinks)-1]) {
									getlinks = getlinks[:len(getlinks)-1]
								}
							}
						}
					} else {
						getlinks = append(getlinks, os.Args[i])
						dpr("check exist old:", gopath+"/src/"+getlinks[len(getlinks)-1])
						if die(gopath + "/src/" + getlinks[len(getlinks)-1]) {
							getlinks = getlinks[:len(getlinks)-1]
						}
					}
				}
			}
			//getlinks = os.Args[i:]
			i = len(os.Args)

			pgkdownload(getlinks, rvpkg, forceget)
			return
		} else if arg == "down" {
			for i = i + 1; i < len(os.Args); i += 1 {
				if os.Args[i] == "az" {
					rvpkg = true
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
					} else if fie(os.Args[i]) {
						lis := ssp(s(fir(os.Args[i])), "\n")
						for _, li := range lis {
							li = strs(li)
							if shp(li, "github.com") {
								getlinks = append(getlinks, li)
							}
						}
					} else {
						getlinks = append(getlinks, os.Args[i])
					}
				}
			}
			//getlinks = os.Args[i:]
			pgkdown(getlinks)
			i = len(os.Args)
			return
		} else if arg == "getl" {
			getl = "true"
			showv = true
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "ra=") {
					rvpkg = sbo(os.Args[i][3:])
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else if spre(os.Args[i], "findv=") {
					getlfindv = os.Args[i][len("findv="):]
				} else if spre(os.Args[i], "fv=") {
					getlfindv = os.Args[i][len("fv="):]
				} else if spre(os.Args[i], "v=") {
					getlfindv = os.Args[i][len("v="):]
				} else if spre(os.Args[i], "showv=") {
					showv = sbo(os.Args[i][len("showv="):])
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
					} else if fie(os.Args[i]) {
						lis := ssp(s(fir(os.Args[i])), "\n")
						for _, li := range lis {
							li = strs(li)
							//if shp(li, "github.com") {
							getlinks = append(getlinks, li)
							//}
						}
					} else {
						getlinks = append(getlinks, os.Args[i])
					}
				}
			}
			//getlinks = os.Args[i:]
			pgkdownloadlatest(getlinks, rvpkg, forceget, getlfindv, "", true)
			return
		} else if arg == "lsv" {
			getl = "true"

			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "ra=") {
					rvpkg = sbo(os.Args[i][3:])
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else if spre(os.Args[i], "findv=") {
					getlfindv = os.Args[i][len("findv="):]
				} else if spre(os.Args[i], "fv=") {
					getlfindv = os.Args[i][len("fv="):]
				} else if spre(os.Args[i], "v=") {
					getlfindv = os.Args[i][len("v="):]
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
					} else if fie(os.Args[i]) {
						lis := ssp(s(fir(os.Args[i])), "\n")
						for _, li := range lis {
							li = strs(li)
							if shp(li, "github.com") {
								getlinks = append(getlinks, li)
							}
						}
					} else {
						getlinks = append(getlinks, os.Args[i])
					}
				}
			}
			pgklsv(getlinks, rvpkg, forceget, getlfindv)
			return
		} else if arg == "getv" {
			getv = "true"
			showv = true
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "ra=") {
					rvpkg = sbo(os.Args[i][3:])
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else if spre(os.Args[i], "findv=") {
					getlfindv = os.Args[i][len("findv="):]
				} else if spre(os.Args[i], "fv=") {
					getlfindv = os.Args[i][len("fv="):]
				} else if spre(os.Args[i], "v=") {
					getlfindv = os.Args[i][len("v="):]
				} else if spre(os.Args[i], "showv=") {
					showv = sbo(os.Args[i][len("showv="):])
				} else if spre(os.Args[i], "vender=true") || os.Args[i] == "vender" {
					vendorpath = regexp.MustCompile("^.*?/go/src/github.com/[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+/").FindAllString(dicur(), 1)[0] + "/vendor/"
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
					} else {
						getlinks = append(getlinks, os.Args[i])
					}
				}
			}
			//getlinks = os.Args[i:]
			i = len(os.Args)
		} else if arg == "fix" {
			fix = "true"
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "ra=") {
					rvpkg = sbo(os.Args[i][3:])
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else if spre(os.Args[i], "fixfromtm=") {
					fixfromtm = spt(os.Args[i][len("fixfromtm="):])
				} else {
					break
				}
			}
			fixlinks = os.Args[i:]
			i = len(os.Args)
		} else if arg == "fixls" {
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "ra=") {
					rvpkg = sbo(os.Args[i][3:])
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else {
					break
				}
			}
			fixlinks = os.Args[i:]
			fixls(fixlinks, rvpkg, forceget)
			return
		} else if arg == "unzip" {
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "ra=") {
					rvpkg = sbo(os.Args[i][3:])
				} else if os.Args[i] == "forceget" {
					forceget = true
				} else if spre(os.Args[i], "findv=") {
					getlfindv = os.Args[i][len("findv="):]
				} else if spre(os.Args[i], "fv=") {
					getlfindv = os.Args[i][len("fv="):]
				} else if spre(os.Args[i], "v=") {
					getlfindv = os.Args[i][len("v="):]
				} else {
					if spre(os.Args[i], "https://") {
						getlinks = append(getlinks, os.Args[i][8:])
					} else if fie(os.Args[i]) {
						lis := ssp(s(fir(os.Args[i])), "\n")
						for _, li := range lis {
							li = strs(li)
							if shp(li, "github.com") {
								getlinks = append(getlinks, li)
							}
						}
					} else {
						getlinks = append(getlinks, os.Args[i])
					}
				}
			}
			githubpkgunzip(getlinks)
			return
		} else if arg == "sha1" {
			save := ""
			savepw := ""
			load := ""
			loadpw := ""
			paths := []s{}
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "save=") {
					save = os.Args[i]
					if si(save, "#") != -1 {
						savepw = save[sli(save, "#")+1:]
					}
				} else if spre(os.Args[i], "load=") {
					load = os.Args[i]
					if si(save, "#") != -1 {
						loadpw = save[sli(save, "#")+1:]
					}
				} else {
					paths = append(paths, os.Args[i])
				}
			}
			wu.Sha1Paths(paths, load, loadpw, save, savepw)
			return
		} else if arg == "sha256" {
			save := ""
			savepw := ""
			load := ""
			loadpw := ""
			paths := []s{}
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "save=") {
					save = os.Args[i]
					if si(save, "#") != -1 {
						savepw = save[sli(save, "#")+1:]
					}
				} else if spre(os.Args[i], "load=") {
					load = os.Args[i]
					if si(save, "#") != -1 {
						loadpw = save[sli(save, "#")+1:]
					}
				} else {
					paths = append(paths, os.Args[i])
				}
			}
			wu.Sha256Paths(paths, load, loadpw, save, savepw)
			return
		} else if arg == "sha512" {
			save := ""
			savepw := ""
			load := ""
			loadpw := ""
			paths := []s{}
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "save=") {
					save = os.Args[i]
					if si(save, "#") != -1 {
						savepw = save[sli(save, "#")+1:]
					}
				} else if spre(os.Args[i], "load=") {
					load = os.Args[i]
					if si(save, "#") != -1 {
						loadpw = save[sli(save, "#")+1:]
					}
				} else {
					paths = append(paths, os.Args[i])
				}
			}
			wu.Sha512Paths(paths, load, loadpw, save, savepw)
			return
		} else if arg == "md5" {
			save := ""
			savepw := ""
			load := ""
			loadpw := ""
			paths := []s{}
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "save=") {
					save = os.Args[i]
					if si(save, "#") != -1 {
						savepw = save[sli(save, "#")+1:]
					}
				} else if spre(os.Args[i], "load=") {
					load = os.Args[i]
					if si(save, "#") != -1 {
						loadpw = save[sli(save, "#")+1:]
					}
				} else {
					paths = append(paths, os.Args[i])
				}
			}
			wu.Md5Paths(paths, load, loadpw, save, savepw)
			return
		} else if arg == "zip" {
			zip = os.Args[i+1]
			i += 1
		} else if arg == "cu" {
			rss := []rune(os.Args[i+1])
			ss := U1{}
			for _, u := range rss {
				ss = append(ss, U1(fmt.Sprintf("%x", u))...)
			}
			pr(s(ss))
			return
		} else if arg == "uc" {
			if strings.Index(os.Args[i+1], "x") != -1 {
				xs := ssp(os.Args[i+1], "x")
				rss := []rune{}
				for _, x := range xs {
					rss = append(rss, rune(hI(x)))
				}
				pr(string(rss))
				return
			} else {
				xs := ssp(os.Args[i+1], "u")
				rss := []rune{}
				for _, x := range xs {
					rss = append(rss, rune(sI(x)))
				}
				pr(string(rss))
				return
			}
		} else if arg == "FileSplitByEnter" || arg == "fsbe" { //split file by end with enter;分割文件;
			size := i8(4 * 1024 * 1024 * 1024)
			for i := 2; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "size=") {
					size = sd(os.Args[i][len("size="):])
					break
				}
			}
			if size <= 0 {
				dpr("size error", size)
				return
			}
			buf := make([]byte, 16*1024*1024)
			for i := 2; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "size=") == false {
					fr, fre := os.OpenFile(os.Args[i], os.O_RDONLY, 0666)
					if fre != nil {
						epr(fre)
					}
					ed, ske := fr.Seek(0, os.SEEK_END)
					if ske != nil {
						epr(ske)
					}
					_, ske = fr.Seek(0, os.SEEK_SET)
					if ske != nil {
						epr(ske)
					}
					segcnt := ed / size
					if ed%size != 0 {
						segcnt += 1
					}
					width := I(math.Ceil(math.Log(f8(segcnt))))
					fnum := 0
					for j := i8(0); j < ed; {
						fmt.Println("split ", fnum, " file:", os.Args[i]+"."+dfs(fnum, width))
						fw, fwe := os.OpenFile(os.Args[i]+"."+dfs(fnum, width), os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
						if fwe == nil {
							for i2 := j; i2 < j+size; j += 16 * 104 * 1024 {
								rdn := i8(16 * 1024 * 1024)
								if j+size-i2 < 16*1024*1024 {
									rdn = j + size - i2
								}
								if i2+rdn > ed {
									rdn = ed - i2
								}
								rdn2, rde := fr.Read(buf[:rdn])
								if rdn2 == I(rdn) {
									if rdn < 16*1024*1024 || i2+rdn == j+size { //最后一块
										if i2+rdn < ed {
											pos := i8(zli(buf[:rdn2], '\n'))
											fw.Write(buf[:pos+1])
											j += size - (rdn - pos - 1)
											fr.Seek(j, os.SEEK_SET)
										} else {
											fw.Write(buf[:rdn2])
											j += size
										}
										fnum += 1
										break
									} else {
										fw.Write(buf[:rdn2])
									}
								} else {
									epr("File read count not equal needs", "read", rdn2, "needs", rdn, "error", rde)
									break
								}
							}
							fw.Close()
						}
					}
					fr.Close()
				}
			}
			return
		} else if arg == "FileSplitBySize" || arg == "fsbs" { //split file by size;分割文件;
			size := i8(4 * 1024 * 1024 * 1024)
			for i := 2; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "size=") {
					size = sd(os.Args[i][len("size="):])
					break
				}
			}
			if size <= 0 {
				dpr("size error", size)
				return
			}
			buf := make([]byte, 16*1024*1024)
			for i := 2; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "size=") == false {
					fr, fre := os.OpenFile(os.Args[i], os.O_RDONLY, 0666)
					if fre != nil {
						epr(fre)
					}
					ed, ske := fr.Seek(0, os.SEEK_END)
					if ske != nil {
						epr(ske)
					}
					_, ske = fr.Seek(0, os.SEEK_SET)
					if ske != nil {
						epr(ske)
					}
					segcnt := ed / size
					if ed%size != 0 {
						segcnt += 1
					}
					width := I(math.Ceil(math.Log(f8(segcnt))))
					for j := i8(0); j < ed; {
						fmt.Println("split ", j/size, " file:", os.Args[i]+"."+dfs(j/size, width))
						fw, fwe := os.OpenFile(os.Args[i]+"."+dfs(j/size, width), os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
						if fwe == nil {
							for i2 := j; i2 < j+size; j += 16 * 104 * 1024 {
								rdn := i8(16 * 1024 * 1024)
								if j+size-i2 < 16*1024*1024 {
									rdn = j + size - i2
								}
								if i2+rdn > ed {
									rdn = ed - i2
								}
								rdn2, rde := fr.Read(buf[:rdn])
								if rdn2 == I(rdn) {
									if rdn < 16*1024*1024 || i2+rdn == j+size { //最后一块
										fw.Write(buf[:rdn2])
										j += size
										break
									} else {
										fw.Write(buf[:rdn2])
									}
								} else {
									epr("File read count not equal needs", "read", rdn2, "nedds", rdn, "error", rde)
									break
								}
							}
							fw.Close()
						}
					}
					fr.Close()
				}
			}
			return
		} else if arg == "FileMerge" || arg == "fm" { // file merge by join symbol; 合并文件;
			var sep, output, trim string
			for _, v := range os.Args[2:] {
				if spre(v, "sep=") {
					sep = sdec(v[4:])
				} else if spre(v, "output=") {
					output = v[7:]
				} else if spre(v, "trim=") {
					trim = v[5:]
				}
			}
			outf := newf(output)
			defer outf.Close()
			buf := make([]byte, 128*1024*1024)
			for i := 2; i < len(os.Args); i += 1 {
				if fie(os.Args[i]) {
					ff, ffe := os.OpenFile(os.Args[i], os.O_RDONLY, 0666)
					if ffe == nil {
						end, _ := ff.Seek(0, os.SEEK_END)
						ff.Seek(0, os.SEEK_SET)
						for j := 0; j < I(end); j += 128 * 1024 * 1024 {
							rdl := 128 * 1024 * 1024
							if I(end)-j < 128*1024*1024 {
								rdl = I(end) - j
							}
							rdn, rde := ff.Read(buf[:rdl])
							if rde == nil || rdn == rdl {
								if j == 0 {
									outf.Write(ztrl(buf[:rdn], trim))
								} else if j+rdn == I(end) {
									outf.Write(ztrr(buf[:rdn], trim))
								} else {
									outf.Write(buf[:rdn])
								}
							} else {
								E("read error", rde, "rdl", rdl, "rdn", rdn, "end", end)
							}
						}
						ff.Close()
						outf.Write(U1(sep))
					}
				}
			}
			return
		} else if arg == "FileMergeEnterJoin" || arg == "fmej" { //merge file by enter join; 合并文件;
			output := "FileMergeEnterJoin" + ds(time.Now().Unix()) + ".txt"
			for i := 2; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "output=") {
					output = os.Args[i][len("output="):]
					break
				}
			}
			fw, fwe := os.OpenFile(output, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
			if fwe == nil {
				for i := 2; i < len(os.Args); i += 1 {
					if spre(os.Args[i], "output=") == false {
						ctt, _ := ioutil.ReadFile(os.Args[i])
						ctt = ztr(ctt, "\r\n")
						fw.Write(ctt)
						fw.Write([]byte("\n"))
					}
				}
				fw.Close()
				fmt.Println("output file path:", output)
			} else {
				fmt.Println("open ", output, "fail", fwe)
			}
			return
		} else if arg == "FileMergeDirectJoin" || arg == "fmdj" { //merge file by direct join; 合并文件;
			output := "FileMergeDirectJoin" + ds(time.Now().Unix()) + ".data"
			for i := 2; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "output=") {
					output = os.Args[i][len("output="):]
					break
				}
			}
			fw, fwe := os.OpenFile(output, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
			buf := make([]byte, 16*1024*1024)
			if fwe == nil {
				for i := 2; i < len(os.Args); i += 1 {
					if spre(os.Args[i], "output=") == false {
						fmt.Println("merge file:", os.Args[i])
						subf, subfe := os.OpenFile(os.Args[i], os.O_RDONLY, 0666)
						if subfe != nil {
							epr(subfe)
						}
						ed, ede := subf.Seek(0, os.SEEK_END)
						if ede != nil {
							epr(ede)
						}
						_, ede = subf.Seek(0, os.SEEK_SET)
						if ede != nil {
							epr(ede)
						}
						for k := i8(0); k < ed; k += 16 * 1024 * 1024 {
							rdn := i8(16 * 1024 * 1024)
							if ed-k < 16*1024*1024 {
								rdn = ed - k
							}
							rdn2, rde := subf.Read(buf[:rdn])
							if rde != nil {
								fmt.Println("read error", rde)
								break
							}
							fw.Write(buf[:rdn2])
						}
						subf.Close()
					}
				}
				fw.Close()
				fmt.Println("output file path:", output)
			} else {
				fmt.Println("open ", output, "fail", fwe)
			}
			return
		} else if arg == "FileContentReplaceByRegex" || arg == "fcrbr" { //file content replace by regex
			filepath := os.Args[i+1]
			findre := os.Args[i+2]
			var repwith string
			if i+3 < len(os.Args) {
				repwith = os.Args[i+3]
			}
			fr, fre := os.OpenFile(filepath, os.O_RDONLY, 0666)
			if fre != nil {
				E(fre)
			}
			ed, ede := fr.Seek(0, os.SEEK_END)
			if ede != nil {
				E(ede)
			}
			_, ede = fr.Seek(0, os.SEEK_SET)
			if ede != nil {
				E(ede)
			}
			buf := make([]byte, 256*1024*1024)
			re, ree := regexp.Compile(findre)
			if ree != nil {
				E(ree)
			}
			fw, fwe := os.OpenFile(filepath+".rep", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
			if fwe != nil {
				E(fwe)
			}
			start := i8(0)
			repcnt := 0
			for i := i8(0); i < ed; {
				rdn := i8(0)
				if start == 0 {
					rdn = 256 * 1024 * 1024
				} else {
					rdn = 256*1024*1024 - start
				}
				if ed-i < rdn {
					rdn = ed - i
				}
				rdn2, rde := fr.Read(buf[start : start+rdn])
				i += rdn
				if rdn2 == 0 || rde != nil {
					break
				}
				rnd3 := i8(rdn2) + start
				maes := re.FindAllSubmatchIndex(buf[:rnd3], -1)
				if len(maes) > 0 {
					repcnt += 1
					if repcnt%100000 == 0 {
						pr("替换找到", repcnt)
					}
					rl := zrxrpma(buf[:maes[len(maes)-1][1]], maes, repwith)
					if i+rdn < ed {
						if rnd3-i8(maes[len(maes)-1][1]) < 32*1024*1024 {
							fw.Write(U1(rl[:len(rl)-len(buf[maes[len(maes)-1][1]:])]))
							copy(buf, buf[maes[len(maes)-1][1]:])
							start = rnd3 - i8(maes[len(maes)-1][1])
						} else {
							fw.Write(U1(rl[:len(rl)-32*1024*1024]))
							copy(buf, buf[rnd3-32*1024*1024:])
							start = 32 * 1024 * 1024
						}
					} else {
						fw.Write(U1(rl))
						fw.Write(U1(buf[i8(maes[len(maes)-1][1]):rnd3]))
					}
				} else {
					if i+rdn < ed {
						fw.Write(U1(buf[:rnd3-32*1024*1024]))
						copy(buf, buf[rnd3-32*1024*1024:])
						start = 32 * 1024 * 1024
					} else {
						fw.Write(U1(buf[:rnd3]))
					}
				}
			}
			fw.Close()
			fr.Close()
			os.Rename(filepath, filepath+".bak")
			os.Rename(filepath+".rep", filepath)
			//os.Move(filepath+".rep",filepath)
			pr("替换文件内容完毕:", filepath)
			return
		} else if arg == "FilePathShowContent" || arg == "fpsc" { //file path show content
			filepath := os.Args[i+1]
			pos := sd(os.Args[i+2])
			var rdn int = 1 * 1024 * 1024
			if i+3 < len(os.Args) {
				rdn = sI(os.Args[i+3])
			}
			ff, ffe := os.OpenFile(filepath, os.O_WRONLY, 0666)
			if ffe != nil {
				E(ffe)
			}
			_, er := ff.Seek(pos, os.SEEK_SET)
			if er != nil {
				E(er)
			}
			buf := make([]byte, rdn)
			ff.Read(buf)
			pr(buf)
			ff.Close()
			return
		} else if arg == "FilePathWriteTextContent" || arg == "fpwtc" {
			filepath := os.Args[i+1]
			pos := sd(os.Args[i+2])
			write_text_or_file := os.Args[i+3]
			ff, ffe := os.OpenFile(filepath, os.O_WRONLY, 0666)
			if ffe != nil {
				E(ffe)
			}
			_, er := ff.Seek(pos, os.SEEK_SET)
			if er != nil {
				E(er)
			}
			if fie(write_text_or_file) {
				write_text_or_file = string(fir(write_text_or_file))
			}
			_, wer := ff.Write(U1(write_text_or_file))
			if wer != nil {
				E(wer)
			}
			ff.Close()
			pr("指定位置写入数据成功")
			return
		} else if arg == "FilePathWriteHexContent" || arg == "fpwhc" {
			filepath := os.Args[i+1]
			pos := sd(os.Args[i+2])
			hex_text_or_file := os.Args[i+3]
			ff, ffe := os.OpenFile(filepath, os.O_WRONLY, 0666)
			if ffe != nil {
				E(ffe)
			}
			_, er := ff.Seek(pos, os.SEEK_SET)
			if er != nil {
				E(er)
			}
			nctt := dehextf(hex_text_or_file)
			_, wer := ff.Write(nctt)
			if wer != nil {
				E(wer)
			}
			ff.Close()
			pr("指定位置写入数据成功")
			return
		} else if arg == "ftrunc" {
			filepath := os.Args[i+1]
			size := sd(os.Args[i+2])
			ff, ffe := os.OpenFile(filepath, os.O_WRONLY, 0666)
			if ffe != nil {
				E(ffe)
			}

			er := ff.Truncate(size)
			if er != nil {
				E(er)
			}
			ff.Close()
			pr("截断文件长度为", size, "成功")
		} else if arg == "fcopyout" {
			filepath := os.Args[i+1]
			copyoutbeg := sd(os.Args[i+2])
			copyouted := sd(os.Args[i+3])
			outpath := os.Args[i+4]
			ff, ffe := os.OpenFile(filepath, os.O_RDONLY, 0666)
			if ffe != nil {
				E(ffe)
			}
			outf, outfe := os.OpenFile(outpath, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
			if outfe != nil {
				E(outfe)
			}

			ed, ede := ff.Seek(0, os.SEEK_END)
			if ede == nil {
				if copyoutbeg >= 0 && copyouted > copyoutbeg {
					_, ske := ff.Seek(copyoutbeg, os.SEEK_SET)
					if ske == nil {
						buf := make([]byte, 128*1024*1024)
						for i := copyoutbeg; i < copyouted; {
							rdn := i8(128 * 1024 * 1024)
							if copyouted-i < rdn {
								rdn = copyouted - i
							}
							n, _ := ff.Read(buf[:rdn])
							i += i8(n)
							if n == 0 {
								break
							}
							outf.Write(buf[:n])
						}
						outf.Close()
						ff.Close()
						pr("已经复制出数据到文件", outpath)
						return
					} else {
						ppr(ske)
						return
					}
				} else {
					wpr("复制段错误", copyoutbeg, copyouted, "file size", ed)
					return
				}
			}
			pr("错误参数", filepath, copyoutbeg, copyouted, outpath)
			return
		} else if arg == "fcopyin" {
			targetfile := os.Args[i+1]
			copyinbeg := sd(os.Args[i+2])
			copyined := sd(os.Args[i+3])
			source_in_file := os.Args[i+4]
			ff, ffe := os.OpenFile(targetfile, os.O_RDWR, 0666)
			if ffe != nil {
				E(ffe)
			}
			srcf, srcfe := os.OpenFile(source_in_file, os.O_RDONLY, 0666)
			if srcfe != nil {
				E(srcfe)
			}
			ted, tede := ff.Seek(0, os.SEEK_END)
			if tede != nil {
				ppr(tede)
			}
			ed, ede := srcf.Seek(0, os.SEEK_END)
			if ede != nil {
				ppr(ede)
			}
			if copyined < copyinbeg {
				ppr("参数错误", "开始", copyinbeg, "结束", copyined)
			}
			buf := make([]byte, 128*1024*1024)
			if copyined <= ted {
				if copyined-copyinbeg < ed {
					fedn := ted + (ed - (copyined - copyinbeg))
					ff.Truncate(fedn)
					//后面的数据往后面移动
					for ted > copyined {
						rdn := i8(128 * 1024 * 1024)
						if ted-rdn < copyined {
							rdn = ted - copyined
						}
						_, ske := ff.Seek(ted-rdn, os.SEEK_SET)
						if ske != nil {
							ppr(ske)
						}
						rn, rde := ff.Read(buf[:rdn])
						if rn == 0 {
							if rde != nil {
								wpr("rde", rde, "seek", ted-rdn)
							}
							break
						}
						ff.Seek(fedn-i8(rn), os.SEEK_SET)
						ff.Write(buf[:rn])
						fedn -= i8(rn)
						ted -= i8(rn)
					}
				} else if copyined-copyinbeg >= 0 && copyined-copyinbeg > ed {
					fedn := ted + ed - (copyined - copyinbeg)
					ff.Truncate(fedn)
					//后面的数据往后面移动
					copyinbegn := copyinbeg + ed
					copyined2 := copyined
					for true {
						rdn := i8(128 * 1024 * 1024)
						if ted-copyined2 < rdn {
							rdn = ted - copyined2
						}
						_, ske := ff.Seek(copyined2, os.SEEK_SET)
						if ske != nil {
							ppr(ske)
						}
						rn, rde := ff.Read(buf[:rdn])
						if rn == 0 {
							if rde != nil {
								wpr("rde", rde, "seek", copyined2)
							}
							break
						}
						_, ske = ff.Seek(copyinbegn, os.SEEK_SET)
						if ske != nil {
							ppr(ske)
						}
						ff.Write(buf[:rn])
						copyinbegn += i8(rn)
						copyined2 += i8(rn)
					}
				}
			}
			_, ske := ff.Seek(copyinbeg, os.SEEK_SET)
			if ske != nil {
				ppr(ske)
			}
			srcf.Seek(0, os.SEEK_SET)
			for i := i8(0); i < ed; {
				rdn := i8(128 * 1024 * 1024)
				if ed-i < rdn {
					rdn = ed - i
				}
				rn, re := srcf.Read(buf[:rdn])
				if rn == 0 || re != nil {
					break
				}
				_, we := ff.Write(buf[:rn])
				if we != nil {
					ppr(we)
				}
				i += i8(rn)
			}
			if copyined > ted {
				ff.Truncate(copyinbeg + ed)
			}
			ff.Close()
			srcf.Close()
			return
		} else if arg == "FullPathRename" || arg == "fpr" {
			repath = os.Args[i+1]
			repath_repw = os.Args[i+2]
			i += 2
		} else if arg == "PathNameRename" || arg == "pnr" {
			ren_find = os.Args[i+1]
			ren_repw = os.Args[i+2]
			i += 2
		} else if arg == "FileNameAddTimeSuffixRename" || arg == "fnatsr" {
			fnrepts_find = os.Args[i+1]
			fnrepts_repw = os.Args[i+2]
			i += 2
		} else if arg == "FileNameOrdinalNumberRename" || arg == "pnonr" {
			fnrepns_find = os.Args[i+1]
			fnrepns_repw = os.Args[i+2]
			i += 2
		} else if arg == "FileExttensionReplace" || arg == "fer" {
			fileextrep_old = os.Args[i+1]
			fileextrep_new = os.Args[i+2]
			i += 2
		} else if arg == "FindFileReplaceContent" || arg == "ffrc" {
			rcfind = os.Args[i+1]
			rcrep = os.Args[i+2]
			i += 2
		} else if arg == "fgen" {
			rcgfind = os.Args[i+1]
			rcgrpw = os.Args[i+2]
			rcgtpl = os.Args[i+3]
			i += 3
		} else if arg == "xtt2mdx" {
			xtthtmldir := os.Args[i+1]
			mdxsrcpath := os.Args[i+2]
			xuetutu2mdxsrc(xtthtmldir, mdxsrcpath)
			return
		} else if arg == "gitmvin" {
			ds := dips(dicur())
			var srcrt, gitdi string
			for _, i8 := range ds {
				if die(i8 + ".git") {
					srcrt = i8
					gitdi = i8 + ".git"
					break
				}
			}
			if srcrt != "" {
				srcpa := dicur()[len(srcrt):]
				gitdipa := gitdi + srcpa + "/.git/"
				if die(gitdipa) == false {
					mkdi(gitdi + srcpa)
					cmd := exec.Command("git", "init", gitdi+srcpa)
					log.Println("初始化git目录:", gitdi+srcpa)
					log.Println(cmd.Run())
				}
				if fie(gitdi+srcpa+"/.gitignore") == false {
					fiw(gitdi+srcpa+"/.gitignore", []byte(`**/*.o
**/*.obj
**/*.lo
**/*.pyc
**/*.pyo
# python动态链接库
#*.pyd
**/.git/
**/*.pdb
**/*.log
**/*.pch
**/*.tlog/
**/*.idb
**/*~
**/*.ipch
**/*.bak
**/*.VC.db
**/.vs/
**/.qtc_clangd/
**/*.ilk
**/*archive/
**/*archives/
**/*backup/
**/bin/
**/*temp/
**/netdisk/
**/*.sdf
**/*book/
**/mdx词典/
**/*.apk
#c动态链接库
**/*.dll
**/*.exe
**/*.test
**/*.pack
**/*temp/
**/*cache/
**/*.7z
`))
				}
				if die(gitdipa) {
					log.Println("移动git目录准备commit", gitdipa, "到", dicur()+"/.git")
					log.Println(os.Rename(gitdipa, dicur()+"/.git"))
					log.Println("移动 '.gitignore'", gitdi+srcpa+"/.gitignore", "到", dicur()+"/.gitignore")
					log.Println(os.Rename(gitdi+srcpa+"/.gitignore", dicur()+"/.gitignore"))
				} else {
					log.Println("没有找到当前目录git目录", gitdipa)
				}
			} else {
				log.Println("没有在父目录中找到同名附加.git目录")
			}
			return
		} else if arg == "gitmvout" {
			ds := dips(dicur())
			var srcrt, gitdi string
			for _, i8 := range ds {
				if die(i8 + ".git") {
					srcrt = i8
					gitdi = i8 + ".git"
					break
				}
			}
			dialldi(dicur(), func(path string, islink bool, di fs.DirEntry) error {
				if die(path + "/.git") {
					srcpa := path[len(srcrt):]
					gitdipa := gitdi + srcpa + "/.git/"
					if die(gitdipa) == false {
						mkdi(gitdi + srcpa)
					}
					log.Println("移动git目录", path+"/.git", " 到 ", gitdipa)
					log.Println(wu.MoveDir(path+"/.git", gitdipa))
					log.Println("移动.gitignore", path+"/.gitignore", " 到 ", gitdi+srcpa+"/.gitignore")
					log.Println(wu.MoveFile(path+"/.gitignore", gitdi+srcpa+"/.gitignore"))
				} else if strings.HasSuffix(path, "/.git/") || strings.HasSuffix(path, "/.git") {
					path = strr(path, "/\\")
					path = path[:strings.LastIndexAny(path, "/\\")]
					srcpa := path[len(srcrt):]
					gitdipa := gitdi + srcpa + "/.git/"
					if die(gitdipa) == false {
						mkdi(gitdi + srcpa)
					}
					log.Println("移动git目录", path+"/.git", " 到 ", gitdipa)
					log.Println(wu.MoveDir(path+"/.git", gitdipa))
					log.Println("移动.gitignore", path+"/.gitignore", " 到 ", gitdi+srcpa+"/.gitignore")
					log.Println(wu.MoveFile(path+"/.gitignore", gitdi+srcpa+"/.gitignore"))
				}
				return nil
			})
			// var srcrt, gitdi string
			// for _, i8 := range ds {
			// 	if die(i8 + ".git") {
			// 		srcrt = i8
			// 		gitdi = i8 + ".git"
			// 		break
			// 	}
			// }
			// if srcrt != "" {
			// 	srcpa := dicur()[len(srcrt):]
			// 	gitdipa := gitdi + srcpa + "/.git/"
			// 	if die(gitdipa) == false {
			// 		mkdi(gitdi + srcpa)
			// 	}
			// 	log.Println("移动git目录回去")
			// 	log.Println(os.Rename(dicur()+"/.git", gitdipa))
			// 	log.Println(os.Rename(dicur()+"/.gitignore", gitdi+srcpa+"/.gitignore"))
			// } else {
			// 	log.Println("没有在父目录中找到同名附加.git目录")
			// }
			return
		} else if arg == "gitc" {
			msg := os.Args[i+1]
			ds := dips(dicur())
			//先移动.git目录到顶部源码目录加.git目录;
			//ds := dips(dicur())
			var srcrt1, gitdi1 string
			for _, i8 := range ds {
				if die(i8 + ".git") {
					srcrt1 = i8
					gitdi1 = i8 + ".git"
					break
				}
			}
			dialldi(dicur(), func(path string, islink bool, di fs.DirEntry) error {
				if die(path + "/.git/") {
					srcpa := path[len(srcrt1):]
					gitdipa := gitdi1 + srcpa + "/.git/"
					if die(gitdipa) == false {
						mkdi(gitdi1 + srcpa)
					}
					log.Println("移动git目录", path+"/.git/", " 到 ", gitdipa)
					log.Println(wu.MoveDir(path+"/.git/", gitdipa))
					log.Println("移动.gitignore", path+"/.gitignore", " 到 ", gitdi1+srcpa+"/.gitignore")
					log.Println(wu.MoveFile(path+"/.gitignore", gitdi1+srcpa+"/.gitignore"))
				} else if strings.HasSuffix(path, "/.git/") || strings.HasSuffix(path, "/.git") {
					path = strr(path, "/\\")
					path = path[:strings.LastIndexAny(path, "/\\")]
					srcpa := path[len(srcrt1):]
					gitdipa := gitdi1 + srcpa + "/.git/"
					if die(gitdipa) == false {
						mkdi(gitdi1 + srcpa)
					}
					log.Println("移动git目录", path+"/.git/", " 到 ", gitdipa)
					log.Println(wu.MoveDir(path+"/.git/", gitdipa))
					log.Println("移动.gitignore", path+"/.gitignore", " 到 ", gitdi1+srcpa+"/.gitignore")
					log.Println(wu.MoveFile(path+"/.gitignore", gitdi1+srcpa+"/.gitignore"))
				}
				return nil
			})
			//再开始git添加提交
			var srcrt, gitdi, subpa, gitdina string
			for _, i8 := range ds {
				if die(i8 + ".git") {
					subpa = dicur()[len(i8):]
					gitdina = dina(i8) + ".git"
					srcrt = i8
					gitdi = i8 + ".git"
					break
				}
			}
			if srcrt != "" {
				srcpa := dicur()[len(srcrt):]
				gitdipa := gitdi + srcpa + "/.git/"
				if die(gitdipa) == false {
					mkdi(gitdi + srcpa)
					cmd := exec.Command("git", "init", gitdi+srcpa)
					log.Println("初始化git目录:", gitdi+srcpa)
					log.Println(cmd.Run())
				}
				if fie(gitdi+srcpa+"/.gitignore") == false {
					fiw(gitdi+srcpa+"/.gitignore", []byte(`*.o
*.obj
*.lo
*.pyc
*.pyo
# python动态链接库
#*.pyd
**/.git/
*.exe
*.pdb
*.log
*.pch
**/*.tlog/
*.idb
*~
*.ipch
*.VC.db
**/.vs/
**/.qtc_clangd/
*.ilk
/archives/
/backup/
/netdisk/
/go/src/github.com/runsys/mwdb/test/
*.sdf
/book/
/mdx词典/
*.apk
*~
#c动态链接库
#*.dll
*.test
*.pack
**temp/
**cache/
*.7z
`))
				}
				if die(gitdipa) {
					log.Println("移动git目录准备commit", gitdipa, "到", dicur()+"/.git/")
					log.Println(os.Rename(gitdipa, dicur()+"/.git/"))
					log.Println("移动 '.gitignore'", gitdi+srcpa+"/.gitignore", "到", dicur()+"/.gitignore")
					log.Println(os.Rename(gitdi+srcpa+"/.gitignore", dicur()+"/.gitignore"))
					cmd := exec.Command("git", "add", ".")
					cmd.Stdout = os.Stdout
					cmd.Stderr = os.Stderr
					cmd.Run()
					cmd1 := exec.Command("git", "commit", "-m", msg)
					cmd1.Stdout = os.Stdout
					cmd1.Stderr = os.Stderr
					cmd1.Run()
					//移动git目录回去
					log.Println("移动git目录回去")
					log.Println(os.Rename(dicur()+"/.git/", gitdipa))
					log.Println(os.Rename(dicur()+"/.gitignore", gitdi+srcpa+"/.gitignore"))
				} else {
					log.Println("没有找到当前目录git目录", gitdipa)
				}
				//在根目录下面找同名代码目录.git目录,找到后备份一个
				for a := 'A'; a <= 'Z'; a += 1 {
					if die(s([]rune{a}) + ":\\" + gitdina) {
						lp("备份.git目录从:", gitdipa, "到:", s([]rune{a})+":\\"+gitdina+"\\"+subpa+"\\.git\\")
						log.Println(wu.BackupDir("", gitdipa, s([]rune{a})+":\\"+gitdina+"\\"+subpa+"\\.git\\"))
						log.Println(wu.BackupFile(gitdi+srcpa+"/.gitignore", s([]rune{a})+":\\"+gitdina+"\\"+subpa+"\\.gitignore"))
					}
				}
			} else {
				log.Println("没有在父目录中找到同名附加.git目录")
			}
			return
		} else if spre(arg, "createdd") {
			ddpath := os.Args[i+1]
			ddsize := sd(os.Args[i+2])
			ff, _ := os.OpenFile(ddpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
			ff.Seek(ddsize-1, os.SEEK_SET)
			ff.Write([]byte{'0'})
			ff.Close()
			return
		} else if spre(arg, "rbn") {
			dpath := os.Args[i+1]
			fn := os.Args[i+2]
			wu.FindReplaceByNewestFile(dpath, fn)
			return
		} else if arg == "size" {
			fsls := fir(os.Args[i+1])
			ls := zsp(fsls, "\n")
			size := i8(0)
			for _, li := range ls {
				size += pasi(s(li))
			}
			dpr("all files size:", sihu(size))
			return
		} else if arg == "lr" {
			find := os.Args[i+1]
			findre := regexp.MustCompile(find)
			rep := os.Args[i+2]
			fiispas := os.Args[i+3:]
			for j := 0; j < len(fiispas); j += 1 {
				pa := fiispas[j]
				if die(pa) {
					allfs := []s{}
					wu.GetDirAllFile(pa, regexp.MustCompile(".*"), &allfs)
					fiispas = append(fiispas, allfs...)
					continue
				}
				dpr("path", pa)
				fsls := fir(pa)
				ls := zsp(fsls, "\n")
				for k, li := range ls {
					inds := findre.FindAllSubmatchIndex(U1(li), -1)
					if len(inds) > 0 {
						ls[k] = wu.FoundAllRegexReplace(U1(li), inds, rep)
					} else {
						ls[k] = li
					}
				}
				fiw(pa, bytes.Join(ls, U1("\n")))
				dpr("done:", pa)
			}
			return
		} else if arg == "ls" {
			depth := 1
			path := ""
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "depth=") {
					depth = sI(os.Args[i][5:])
				} else {
					path = os.Args[i]
				}
			}
			//path := os.Args[i+1]
			if depth == 1 {
				rds, rde := os.ReadDir(path)
				if rde == nil {
					ls := []byte{}
					for _, rd := range rds {
						nin, nine := rd.Info()
						if nine == nil {
							ls = append(ls, U1(sihu(nin.Size())+" "+tiso(nin.ModTime())+" "+Is(bnI(rd.IsDir()))+" "+rd.Name()+"\n")...)
						} else {
							ls = append(ls, U1(sihu(0)+" "+tiso(time.Unix(0, 0))+" "+Is(bnI(rd.IsDir()))+" "+rd.Name()+"\n")...)
						}
					}
					dpr(s(ls))
				}
			} else {
				var fis []string
				path = wu.ToAbsolutePath(path)
				wu.GetDirDirsFilesWithDeep(path, 1, depth, &fis)
				ls := []byte{}
				for _, pa := range fis {
					st, ste := os.Stat(pa)
					if ste == nil {
						ls = append(ls, U1(sihu(st.Size())+" "+tiso(st.ModTime())+" "+Is(bnI(st.IsDir()))+" "+pa[len(path):]+"\n")...)
					} else {
						ls = append(ls, U1(sihu(0)+" "+tiso(time.Unix(0, 0))+" "+"-1"+" "+pa[len(path):]+"\n")...)
					}
				}
				dpr(s(ls))
			}
			return
		} else if arg == "lsn" {
			depth := 1
			path := ""
			for i = i + 1; i < len(os.Args); i += 1 {
				if spre(os.Args[i], "depth=") {
					depth = sI(os.Args[i][5:])
				} else {
					path = os.Args[i]
				}
			}
			//path := os.Args[i+1]
			if depth == 1 {
				rds, rde := os.ReadDir(path)
				if rde == nil {
					ls := []byte{}
					for _, rd := range rds {
						_, nine := rd.Info()
						if nine == nil {
							ls = append(ls, U1(rd.Name()+"\n")...)
						} else {
							ls = append(ls, U1(rd.Name()+"\n")...)
						}
					}
					dpr(s(ls))
				}
			} else {
				var fis []string
				path = wu.ToAbsolutePath(path)
				wu.GetDirDirsFilesWithDeep(path, 1, depth, &fis)
				ls := []byte{}
				for _, pa := range fis {
					_, ste := os.Stat(pa)
					if ste == nil {
						ls = append(ls, U1(pa[len(path):]+"\n")...)
					} else {
						ls = append(ls, U1(pa[len(path):]+"\n")...)
					}
				}
				dpr(s(ls))
			}
			return
		} else if arg == "spider" {
			sav := distd(os.Args[i+1])
			downurlregex := os.Args[i+2]
			wsurls := os.Args[i+3:]
			tasks := make(map[s]byte, 0)
			for _, u := range wsurls {
				tasks[u] = 0
			}
			fiw(sav+"wu_spidertask.urlregex", U1(downurlregex))
			httpSpider(tasks, downurlregex, sav, nil, false)
			return
		} else if arg == "spidertask" || arg == "mirrorsite" {
			sav := distd(os.Args[i+1])
			downurlregex := ""
			wsurls := []s{}
			if spre(os.Args[i+2], "urlregex=") {
				downurlregex = os.Args[i+2]
				fiw(sav+"wu_spidertask.urlregex", U1(downurlregex))
				wsurls = os.Args[i+3:]
			} else {
				downurlregex = s(fir(sav + "wu_spidertask.urlregex"))
				wsurls = os.Args[i+2:]
			}
			tasks := firmap[s, byte](sav + "wu_spidertask.urls")
			for _, u := range wsurls {
				tasks[u] = 0
			}
			httpSpider(tasks, downurlregex, os.Args[i+1], nil, true)
			return
		} else if arg == "dl" {
			var savedir string
			if spre(os.Args[i+1], "http") == false {
				savedir = distd(os.Args[i+1])
				i += 1
			}
			for j := i + 1; j < len(os.Args); {
				u := os.Args[j]
				var reqs []string
				if u[len(u)-1] == ']' {
					u = u[:len(u)-1]
					ul := sli(u, "[")
					reqstr := u[ul+1:]
					u = u[:ul]
					reqls := ssp(reqstr, "`")
					for _, req := range reqls {
						reqi := si(req, ":")
						if reqi != -1 {
							reqs = append(reqs, req[:reqi])
							reqs = append(reqs, req[reqi+1:])
						}
					}
				}
				var savename string
				if j+1 < len(os.Args) && spre(os.Args[j+1], "http") == false {
					savename = os.Args[j+1]
					j += 2
				} else {
					j += 1
				}
				var uf *os.File
				if savename == "" {
					urlfn := []rune(uden(urlde(u)))
					if len(urlfn) > 256 {
						urlfn = urlfn[len(urlfn)-256:]
					}
					dpr("URL", u, "保存路径:", savedir+s(urlfn))
					uf = openf(savedir + s(urlfn))
				} else if savename == "stdout" {
					dpr("URL", u, "保存路径stdout")
				} else {
					dpr("URL", u, "保存路径", savedir+savename)
					uf = openf(savedir + savename)
				}
				outf := func(data U1) error {
					if savename == "stdout" {
						_, er := os.Stdout.Write(data)
						return er
					} else if uf != nil {
						_, er := uf.Write(data)
						return er
					}
					return errors.New("output writor error")
				}
				speedf := func(bps, pt f8) error {
					dpr("speed", sihu(bps)+"/s", "percent", fround(pt, 2)+"%")
					return nil
				}
				checkheadf := func(head http.Header) bool {
					headstr := map[string][]string(head)
					pr("head", headstr)
					return true
				}
				dpr("开始下载", u)
				reqs = append([]s{"User-Agent", UserAgentRand(),
					"Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
					"Accept-Encoding", "gzip, deflate", //, br, zstd",
					"Accept-Language", "zh-CN,zh;q=0.8,zh-TW;q=0.7,zh-HK;q=0.5,en-US;q=0.3,en;q=0.2",
					"Connection", "keep-alive",
					"DNT", "1",
					"Host", UrlHome(u),
					"Priority", "u=0, i",
					"Sec-Fetch-Dest", "document",
					"Sec-Fetch-Mode", "navigate",
					"Sec-Fetch-Site", "none",
					"Sec-Fetch-User", "?1",
					"Upgrade-Insecure-Requests", "1",
				}, reqs...)
				_, cookie, httpcode, redi := post(u, nil, reqs, nil, D32s, D64h, false, checkheadf, nil, outf, speedf, "")
				dpr("url", u, "down result:", "cookie", cookie, "httpcode", httpcode, "redi", redi)
				if uf != nil {
					uf.Close()
				}
			}
			return
		} else if arg == "unicode" {
			savepath := os.Args[i+1]
			us := []rune{}
			for i := 1; i < 65536; i += 1 {
				if i != utf8bom {
					us = append(us, rune(i))
				}
			}
			u8u := U1(s(us))
			dpr("unicode utf8 length", savepath, len(u8u))
			fiw(savepath, u8u)
			return
		} else if arg == "csl" {
			path := os.Args[i+1]
			ctt := fir(path)
			ls := zsp(ctt, "\n")
			count := make([]int, len(ls))
			counti := -1
			cur := []byte{}
			for _, li := range ls {
				if zcmp(li, cur) == 0 {
					if counti == -1 {
						counti = 0
					}
					count[counti] += 1
				} else {
					cur = li
					counti += 1
					count[counti] = 1

				}
			}
			for i := 0; i < counti+1; i += 1 {
				cur = append(cur, U1(Is(count[i]))...)
				cur = append(cur, '\n')
			}
			fiw(path+".csl.log", cur)
			return
		} else if i != 0 {
			unknows = append(unknows, arg)
		}
	}

	if len(unknows) > 0 {
		wpr("Unknow parameter", strings.Join(unknows, " \n"))
		return
	}

	if cleandir != "" || showparam || src != "" && strings.Index(src, wu.AppDir()) != -1 || src != "" && strings.Index(wu.AppDir(), src) != -1 || tar != "" && strings.Index(tar, wu.AppDir()) != -1 || tar != "" && strings.Index(wu.AppDir(), tar) != -1 || hashdir != "" && strings.Index(hashdir, wu.AppDir()) != -1 || hashdir != "" && strings.Index(wu.AppDir(), hashdir) != -1 {
		fmt.Println("app directory", wu.AppDir(), " device disconnected save here")
		fmt.Println("source directory", src)
		fmt.Println("target directory", tar)
		fmt.Println("cleantarget", cleantarget)
		fmt.Println("cttcmp", cttcmp)
		fmt.Println("bimerge", bimerge)
		fmt.Println("sha1check", sha1check)
		fmt.Println("srcaesfile", srcaesfile)
		fmt.Println("taraesfile", taraesfile)
		fmt.Println("sha1sfile", sha1sfile)
		fmt.Println("overwritenewer", overwritenewer)
		fmt.Println("findsamesha1files", findsamesha1files)
		fmt.Println("hashdir", hashdir)
		fmt.Println("verifydir", verifydir)
		fmt.Println("comparesha1sfile", comparesha1sfile)
		fmt.Println("extractprefix", extractprefix)
		fmt.Println("cleandirtest", cleandirtest)
		fmt.Println("cleandir", cleandir)
		fmt.Println("cleanwubkf", cleanwubkf)
		fmt.Println("timeloop", timeloop)
		fmt.Println("timemin", timemin)
		fmt.Println("timemax", timemax)
		fmt.Println("compressfile", compressfile)
		fmt.Println("compressdir", compressdir)
		fmt.Println("exclsrcpaths", exclsrcpaths)
		fmt.Println("targetfiles", targetfiles)
		fmt.Println("sourefiles", sourefiles)
		fmt.Println("modtimeonly", modtimeonly)
		fmt.Println("pathregex", pathregex)
		fmt.Println("pathexclregex", pathexclregex)
		fmt.Println("nameregex", nameregex)
		fmt.Println("contentregex", contentregex)
		fmt.Println("depth", depth)
		time.Sleep(3 * time.Second)
	}

	if monitor {
		MonFolder(src, tar)
		select {}
	}

	if get != "" {
		pgkdownload(getlinks, rvpkg, forceget)
		return
	}
	if getl != "" {
		pgkdownloadlatest(getlinks, rvpkg, forceget, getlfindv, "", showv)
		return
	}
	if getv != "" {
		pgkdownloadlatest(getlinks, rvpkg, forceget, getlfindv, vendorpath, showv)
		return
	}
	if fix != "" {
		dpr("fixfromtm", fixfromtm)
		fixdownload(fixlinks, rvpkg, forceget)
		return
	}
	if len(sha1ps) > 0 {
		PathsSha1(sha1ps)
		return
	}
	if len(sha256ps) > 0 {
		PathsSha256(sha256ps)
		return
	}
	if len(sha512ps) > 0 {
		PathsSha512(sha512ps)
		return
	}
	if len(md5ps) > 0 {
		PathsMd5(md5ps)
		return
	}

	if cmpop != "" {
		return
	}
	
	if cat != "" {
		ctt, _ := ioutil.ReadFile(catpath)
		pr(s(ctt))
		return
	}
	if mkdir != "" {
		os.MkdirAll(mkdirpath, 0666)
		return
	}
	if del != "" {
		if wu.IsFile(delpath) {
			os.Remove(delpath)
		} else {
			wu.DelDir(delpath)
		}
		return
	}
	//C:\Users\wlb\AppData\Local\Microsoft\Windows\INetCache\IE\21JYAY8Q\unknown_20230711094537[1].m4a
	// LP(os.ReadDir(`C:\Users\wlb\AppData\Local\Microsoft\Windows\INetCache\IE\MGRC6W0V\`))
	// return
	if erasedir != "" {
		t := time.Now()
		cnt := 0
		lp("Warning!!! this action will erase all data in folder", erasedir, "after 5 second.\nstop by CTRL+C")
		time.Sleep(5 * time.Second)
		wpr("Erase directory files first 4KB")
		EraseDirFirst4KB(erasedir, &t, &cnt)
		wpr("Erase directory files first 4KB finish")
		wpr("Erase directory files last 4KB")
		EraseDirLast4KB(erasedir, &t, &cnt)
		wpr("Erase directory files last 4KB finish")
		wpr("Rand erase large files data 2%")
		EraseDir(erasedir, &t, &cnt)
		wpr("Rand erase large files data 2% finish")
		return
	}
	if timeloop != 0 {
		for true {
			dpr("开始备份", time.Now())
			rulepath := src + "wubkignore.rules"
			src = wu.ToAbsolutePath(src)
			srcls := strings.Split(src, "/")
			for len(srcls) > 0 && wu.FileExists(strings.Join(srcls, "/")+"/"+"wubkignore.rules") == false {
				srcls = srcls[:len(srcls)-1]
			}
			rulepath = strings.Join(srcls, "/") + "/" + "wubkignore.rules"
			dpr("rule path", rulepath)
			ctt, _ := ioutil.ReadFile(rulepath)
			BackupDir(string(ctt), src, tar, timemin)
			for si, src := range srcs {
				rulepath := src + "wubkignore.rules"
				src = wu.ToAbsolutePath(src)
				srcls := strings.Split(src, "/")
				for len(srcls) > 0 && wu.FileExists(strings.Join(srcls, "/")+"/"+"wubkignore.rules") == false {
					srcls = srcls[:len(srcls)-1]
				}
				rulepath = strings.Join(srcls, "/") + "/" + "wubkignore.rules"
				dpr("rule path", rulepath)
				ctt, _ := ioutil.ReadFile(rulepath)
				BackupDir(string(ctt), src, tars[si], timemin)
			}
			dpr("备份完成", time.Now())
			time.Sleep(time.Duration(timeloop) * time.Second)
		}
		dpr("定时备份完成")
		return
	}
	if sourefiles != "" {
		cnt := 0
		ctt, fe := ioutil.ReadFile(sourefiles)
		if fe == nil {
			lis := strings.Split(string(ctt), "\n")
			for _, li := range lis {
				tiso := strings.Split(li, "\t")
				if len(tiso) > 0 {
					tarp := tar + tiso[0][len(src):]
					srcinfo, srce := os.Stat(tiso[0])
					tarinfo, tare := os.Stat(tarp)
					wpr(tiso[0], tarp)
					if srce == nil && tare != nil || srce == nil && tare == nil && srcinfo.ModTime().Unix() > tarinfo.ModTime().Unix() && abs[int64](srcinfo.ModTime().Unix()-tarinfo.ModTime().Unix()) > 1 || srce == nil && tare == nil && abs[int64](srcinfo.ModTime().Unix()-tarinfo.ModTime().Unix()) > 1 && overwritenewer || srce == nil && tare == nil && abs[int64](srcinfo.ModTime().Unix()-tarinfo.ModTime().Unix()) <= 1 && srcinfo.Size() != tarinfo.Size() {
						if tare == nil && modtimeonly {
							if cnt%100 == 0 {
								dpr("modtimeonly", cnt, "from", tiso[0], "to", tarp, srcinfo.ModTime().Format(time.RFC3339))
							}
							os.Chtimes(tarp, time.Unix(srcinfo.ModTime().Unix(), 0), time.Unix(srcinfo.ModTime().Unix(), 0))
						} else {
							if cnt%100 == 0 {
								dpr("backup", cnt, "from", tiso[0], "to", tarp)
							}
							BackupFileWithSha1(tiso[0], tarp, false)
						}
						cnt += 1
					}
				}
			}
		} else {
			wpr(fe)
		}
		fmt.Println("备份文件数量", cnt)
		return
	}
	if targetfiles != "" {
		cnt := 0
		ctt, fe := ioutil.ReadFile(targetfiles)
		if fe == nil {
			lis := strings.Split(string(ctt), "\n")
			for _, li := range lis {
				tiso := strings.Split(li, "\t")
				if len(tiso) > 0 {
					srcp := src + tiso[0][len(tar):]
					srcinfo, srce := os.Stat(srcp)
					tarinfo, tare := os.Stat(tiso[0])
					if srce == nil && tare != nil || srce == nil && tare == nil && srcinfo.ModTime().Unix() > tarinfo.ModTime().Unix() && abs[int64](srcinfo.ModTime().Unix()-tarinfo.ModTime().Unix()) > 1 || srce == nil && tare == nil && abs[int64](srcinfo.ModTime().Unix()-tarinfo.ModTime().Unix()) > 1 && overwritenewer || srce == nil && tare == nil && abs[int64](srcinfo.ModTime().Unix()-tarinfo.ModTime().Unix()) <= 1 && srcinfo.Size() != tarinfo.Size() {
						if tare == nil && modtimeonly {
							if cnt%100 == 0 {
								dpr("modtimeonly", cnt, "from", srcp, "to", tiso[0], srcinfo.ModTime().Format(time.RFC3339), time.Unix(srcinfo.ModTime().Unix(), 0).Format(time.RFC3339), tarinfo.ModTime().Format(time.RFC3339), time.Unix(tarinfo.ModTime().Unix(), 0).Format(time.RFC3339))
							}
							os.Chtimes(tiso[0], time.Unix(srcinfo.ModTime().Unix(), 0), time.Unix(srcinfo.ModTime().Unix(), 0))
						} else {
							if cnt%100 == 0 {
								dpr("backup", cnt, "from", srcp, "to", tiso[0])
							}
							BackupFileWithSha1(srcp, tiso[0], false)
						}
						cnt += 1
					}
				}
			}
		} else {
			wpr(fe)
		}
		fmt.Println("备份文件数量", cnt)
		return
	}
	if cleanbylist != "" {
		cnt := 0
		//cntfound := 0
		ctt, fe := ioutil.ReadFile(cleanbylist)
		if fe == nil {
			lis := strings.Split(string(ctt), "\n")
			st := time.Now()
			for _, li := range lis {
				li = tri(li, " \r\n\t")
				if li == "" {
					continue
				}
				tiso := strings.Split(li, "\t")
				if len(tiso) > 0 {
					if strings.IndexAny(tiso[0], "*?|\"><") == -1 {
						if strings.HasSuffix(li, "/") {
							dpr("remove dir", li)
							rde := os.RemoveAll(li)
							if rde != nil {
								wpr("remove dir error", rde, li)
							} else {
								cnt += 1
							}
						} else {
							if time.Now().Unix()-st.Unix() >= 8 {
								st = time.Now()
								fmt.Println("remove file", tiso[0])
							}
							rde := os.Remove(tiso[0])
							if rde != nil {
								fmt.Println("remove file error", rde, li)
							} else {
								cnt += 1
							}
						}
					}
				}
			}
		} else {
			wpr(fe)
		}
		dpr("删除文件数量", cnt) //, "删除目录数量", cntfound)
		return
	}
	if cleanwubkf != "" {
		rt := time.Now()
		cnt := 0
		dcnt := 0
		Cleanwubkf(cleanwubkf, cleanwubkf, timemin, timemax, &rt, &cnt, &dcnt)
		fmt.Println("clean wubkf OK. clean count", dcnt)
		return
	}
	if copyoutdir != "" {
		if searchdir == "" {
			searchdir = dicur()
		}
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, contentregexre *regexp.Regexp
		if pathregex != "" {
			pathregexre = regexp.MustCompile(pathregex)
		}
		if contentregex != "" {
			contentregexre = regexp.MustCompile(contentregex)
		}
		wpr("pathregexre", pathregexre, "searchdir", searchdir, "copyoutdir", copyoutdir)
		CopyOut(searchdir, searchdir, copyoutdir, timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, contentregexre)
		fmt.Println("copy out OK. count", cntfound)
		return
	}
	if moveoutdir != "" {
		if searchdir == "" {
			searchdir = dicur()
		}
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, contentregexre *regexp.Regexp
		if pathregex != "" {
			pathregexre = regexp.MustCompile(pathregex)
		}
		if contentregex != "" {
			contentregexre = regexp.MustCompile(contentregex)
		}
		wpr("pathregexre", pathregexre, "searchdir", searchdir, "moveoutdir", moveoutdir)
		MoveOut(searchdir, searchdir, moveoutdir, timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, contentregexre)
		fmt.Println("move out OK. count", cntfound)
		return
	}
	if dirname2filenamedir != "" {
		if dirname2filenamedir == "" {
			dirname2filenamedir = dicur()
		}
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, contentregexre *regexp.Regexp
		if pathregex != "" {
			pathregexre = regexp.MustCompile(pathregex)
		}
		if contentregex != "" {
			contentregexre = regexp.MustCompile(contentregex)
		}
		wpr("pathregexre", pathregexre, "searchdir", searchdir, "dirname2filenamedir", dirname2filenamedir)
		DirName2FileName(dirname2filenamedir, dirname2filenamedir, dirname2filenamedir, timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, contentregexre)
		fmt.Println("dir name add to file name OK. count", cntfound)
		return
	}
	if zip != "" {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		wu.ZipDir(zip, searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre)
		fmt.Println("zip OK. count", cntfound)
		return
	}
	if repath != "" && (searchdir != "" || pathregex != "" || nameregex != "" || contentregex != "" || timemin.IsZero() || timemax.Unix() != math.MaxInt64/2 || sizemin != 0 || sizemax != math.MaxInt64 || depth != math.MaxInt64) {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, nil, nil, ff, fd, 0, depth, false)
		for _, f8 := range ffs {
			f2 := zrex(U1(f8), repath, repath_repw, -1)
			wpr("rename:", f8, "to", s(f2), "rep_expr", repath_repw)
			if s(f8) != repath_repw {
				if fie(s(f2)) {
					//f2s := fpalsi(s(f2), pre)
					mve := fimv(f8, s(f2))
					if mve != nil {
						pr("移动文件错误", s(f8), "to", s(f2), "error", mve)
					}
				} else {
					mve := dimv(f8, s(f2))
					if mve != nil {
						pr("移动目录错误", s(f8), "to", s(f2), "error", mve)
					}
				}
			} else {
				wpr("匹配失败原路径", s(f2))
			}
		}
		fmt.Println("Rename OK. count", cntfound)
		return
	}

	if ren_find != "" && (searchdir != "" || pathregex != "" || nameregex != "" || contentregex != "" || timemin.IsZero() || timemax.Unix() != math.MaxInt64/2 || sizemin != 0 || sizemax != math.MaxInt64 || depth != math.MaxInt64) {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, nil, nil, ff, fd, 0, depth, false)
		for _, f8 := range ffs {
			fdi := padi(f8)
			fna := pana(f8)
			fnp := fdi + srex(fna, ren_find, ren_repw, -1)
			if fie(s(f8)) {
				//f2s := fpalsi(s(fnp), pre)
				fmt.Println("rename from", f8, "to", fnp)
				er := fimv(f8, s(fnp))
				if er != nil {
					fmt.Println(er)
				}
			} else {
				fmt.Println("rename from", f8, "to", fnp)
				er := dimv(f8, s(fnp))
				if er != nil {
					fmt.Println(er)
				}
			}
		}
		fmt.Println("文件名替换数量", cntfound)
		return
	}

	if fnrepts_find != "" && (searchdir != "" || pathregex != "" || nameregex != "" || contentregex != "" || timemin.IsZero() || timemax.Unix() != math.MaxInt64/2 || sizemin != 0 || sizemax != math.MaxInt64 || depth != math.MaxInt64) {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, nil, nil, ff, fd, 0, depth, false)
		fnrepts_findre, fnrepts_finde := regexp.Compile(fnrepts_find)
		if fnrepts_finde != nil {
			epr(fnrepts_finde)
		}
		if fnrepts_repw == "<empty>" {
			fnrepts_repw = ""
		}
		for _, f8 := range ffs {
			fdi := padi(f8)
			fna := pana(f8)
			fnpa := fdi + fnrepts_findre.ReplaceAllString(fna, fnrepts_repw)
			if fie(s(f8)) {
				f2s := firpdot(s(fnpa), "_"+ds(now().UnixNano())+".")
				fmt.Println("rename from", f8, "to", f2s, "primer path", fnpa)
				fimv(f8, s(f2s))
			} else {
				fmt.Println("rename from", f8, "to", fnpa)
				dimv(f8, s(fnpa))
			}
		}
		fmt.Println("文件名替换数量", cntfound)
		return
	}

	if fileextrep_old != "" && fileextrep_new != "" {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = ".*[.]" + fileextrep_old + "$"
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, nil, nil, ff, fd, 0, depth, false)
		for i, f8 := range ffs {
			strings.Replace(fileextrep_new, "<No>", Is(i), -1)
			fmt.Println("rename from", f8, "to", f8[:len(f8)-len(fileextrep_old)]+fileextrep_new)
			fmt.Println(fimv(f8, f8[:len(f8)-len(fileextrep_old)]+fileextrep_new))
		}
		fmt.Println("文件名后缀替换数量", len(ffs))
		return
	}

	if fnrepns_find != "" && (searchdir != "" || pathregex != "" || nameregex != "" || contentregex != "" || timemin.IsZero() || timemax.Unix() != math.MaxInt64/2 || sizemin != 0 || sizemax != math.MaxInt64 || depth != math.MaxInt64) {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, nil, nil, ff, fd, 0, depth, false)
		fnrepns_findre, fnrepns_finde := regexp.Compile(fnrepns_find)
		if fnrepns_finde != nil {
			epr(fnrepns_finde)
		}
		if fnrepns_repw == "<empty>" {
			fnrepns_repw = ""
		}
		for _, f8 := range ffs {
			fdi := padi(f8)
			fna := pana(f8)
			fnpa := fdi + fnrepns_findre.ReplaceAllString(fna, fnrepns_repw)
			if fie(s(f8)) {
				fnum := 1
				var f2s s
				for {
					f2s = firpdot(s(fnpa), "_"+Is(fnum)+".")
					if !fie(s(f2s)) {
						break
					} else {
						fnum += 1
					}
				}
				fmt.Println("rename from", f8, "to", f2s, "primer path", fnpa)
				fimv(f8, s(f2s))
			} else {
				fmt.Println("rename from", f8, "to", fnpa)
				dimv(f8, s(fnpa))
			}
		}
		fmt.Println("文件名替换数量", cntfound)
		return
	}

	if rcfind != "" && ff && (searchdir != "" || pathregex != "" || nameregex != "" || contentregex != "" || timemin.IsZero() || timemax.Unix() != math.MaxInt64/2 || sizemin != 0 || sizemax != math.MaxInt64 || depth != math.MaxInt64) {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, nil, nil, ff, fd, 0, depth, false)
		if rcrep == "<empty>" {
			rcrep = ""
		}
		for _, f8 := range ffs {
			ctt, ctte := ioutil.ReadFile(f8)
			if ctte == nil {
				ctt2 := zrex(ctt, rcfind, rcrep, -1)
				ioutil.WriteFile(f8, ctt2, 0666)
			}
		}
		fmt.Println("Replace file contencet OK. count", cntfound)
		return
	}

	if rcgfind != "" {
		rcgrwc, f1e := ioutil.ReadFile(rcgrpw)
		if f1e != nil {
			fmt.Println("模板文件没打开,当作生成字符串")
			rcgrwc = []byte(rcgrpw)
		}
		//rcg replace with line format: newfilename:replace_with|:newfilename:replace_with...
		var lis []string
		if strings.Index(s(rcgrwc), "`") != -1 {
			lis = ssp(s(rcgrwc), "`")
		} else {
			lis = ssp(s(rcgrwc), "\n")
		}
		ctt, f2e := ioutil.ReadFile(rcgtpl)
		if len(ctt) == 0 || f2e != nil {
			log.Println("模板文件数据为空!")
		}
		cnt := 0
		if f2e == nil {
			var nctt []byte
			for _, li := range lis {
				li = strings.Trim(li, " \r\n\t")
				if li == "" {
					continue
				}
				p := strings.Index(li, ":")
				nfin := li[:p]
				repw := li[p+1:]
				ctt2 := wu.FindAllRegexReplace(ctt, rcgfind, repw)
				ctt2 = ztr(ctt2, "\r\n\t ")
				if nfin != "" {
					oldctt := fir(nfin)
					var um []byte
					if len(oldctt) > 0 {
						mas := regexp.MustCompile("[\r\n]+//none generated[\r\n]+").FindAllIndex(oldctt, 1)
						if len(mas) > 0 {
							um = oldctt[mas[0][0]:]
						}
					}
					ioutil.WriteFile(nfin, append(ctt2, um...), 0666)
				} else {
					nctt = append(nctt, U1("\n\n")...)
					nctt = append(nctt, ctt2...)
				}
				cnt += 1
			}
			if len(nctt) > 0 {
				oldctt := fir(rcgtpl + ".gen")
				var um []byte
				if len(oldctt) > 0 {
					p1 := strings.Index(s(oldctt), "\n//none generated\n")
					if p1 != -1 {
						um = oldctt[p1:]
					}
				}
				ioutil.WriteFile(rcgtpl+".gen", append(nctt, um...), 0666)
			}
		}
		fmt.Println("Replace file and generate OK. count", cnt)
		return
	}

	if cleantarget == false && cttcmp == false && (searchdir != "" || pathregex != "" || nameregex != "" || contentregex != "" || timemin.Equal(tmzero()) == false || timemax.Unix() != math.MaxInt64/2 || sizemin != 0 || sizemax != math.MaxInt64 || depth != math.MaxInt64) {
		if searchdir == "" {
			searchdir = wu.CurDir()
		}
		pathregex = regexp.MustCompile("[/\\\\]").ReplaceAllString(pathregex, "[/\\\\]")
		rt := time.Now()
		cnt := 0
		cntfound := 0
		var pathregexre, pathexclre, namere, contentregexre *regexp.Regexp
		if pathregex != "" {
			pathregex = sra(pathregex, "\\", "/")
			var er error
			pathregexre, er = regexp.Compile(pathregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if pathexclregex != "" {
			var er error
			pathexclre = regexp.MustCompile(pathexclregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if nameregex != "" {
			var er error
			namere = regexp.MustCompile(nameregex)
			if er != nil {
				lp(er)
				return
			}
		}
		if contentregex != "" {
			var er error
			contentregexre = regexp.MustCompile(contentregex)
			if er != nil {
				lp(er)
				return
			}
		}
		ffs := []string{}
		fssize := []int64{}
		fsmodtm := []int64{}
		wu.SearchDir(searchdir, searchdir, "", timemin, timemax, sizemin, sizemax, &rt, &cnt, &cntfound, pathregexre, pathexclre, namere, contentregexre, &ffs, &fssize, &fsmodtm, ff, fd, 0, depth, sortp <= 0)
		if sortp == 1 { //sort by size
			var fpat s
			var fmot i8
			qsn[int64](dcmp, func(p int) {
				fpat = ffs[p]
				fmot = fsmodtm[p]
			}, func(lp, ri int) {
				ffs[lp] = ffs[ri]
				fsmodtm[lp] = fsmodtm[ri]
			}, func(p int) {
				ffs[p] = fpat
				fsmodtm[p] = fmot
			}, fssize, 0, len(fssize)-1)
			for i, f8 := range ffs {
				dpr(f8 + "\t" + sihu(fssize[i]) + "\t" + secisosec(fsmodtm[i]))
			}
		} else if sortp == 2 { //sort by modify time
			var fpat s
			var fsiz i8
			qsn[int64](dcmp, func(p int) {
				fpat = ffs[p]
				fsiz = fssize[p]
			}, func(lp, ri int) {
				ffs[lp] = ffs[ri]
				fssize[lp] = fssize[ri]
			}, func(p int) {
				ffs[p] = fpat
				fssize[p] = fsiz
			}, fsmodtm, 0, len(fsmodtm)-1)
			for i, f8 := range ffs {
				dpr(f8 + "\t" + sihu(fssize[i]) + "\t" + secisosec(fsmodtm[i]))
			}
		} else if sortp == 3 { //sort by file path
			var fmot i8
			var fsiz i8
			qsn[s](scmp, func(p int) {
				fmot = fsmodtm[p]
				fsiz = fssize[p]
			}, func(lp, ri int) {
				fsmodtm[lp] = fsmodtm[ri]
				fssize[lp] = fssize[ri]
			}, func(p int) {
				fsmodtm[p] = fmot
				fssize[p] = fsiz
			}, ffs, 0, len(ffs)-1)
			for i, f8 := range ffs {
				dpr(f8 + "\t" + sihu(fssize[i]) + "\t" + secisosec(fsmodtm[i]))
			}
		}

		fmt.Println("search OK. count", cntfound)
		return
	}
	if hashdir != "" {
		if hashdir == "" {
			fmt.Println("hashdir empty error")
			return
		}
		hashdir = wu.StdDir(hashdir)
		testf, testfe := os.OpenFile(hashdir+"src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
		if testfe != nil {
			fmt.Println("Source folder create file error", testfe)
			//return
			testf, testfe = os.OpenFile(appdir()+"/src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
			if testfe != nil {
				fmt.Println("Source folder create file error", testfe)
				return
			} else {
				testf.Close()
				os.Remove(hashdir + "src_test_create.sha1s.wu.zflat")
			}
		} else {
			testf.Close()
			os.Remove(hashdir + "src_test_create.sha1s.wu.zflat")
		}

		deam := make(map[string]string, 0)
		if sha1sfile != "" {
			ent, ente := ioutil.ReadFile(sha1sfile)
			if ente != nil {
				fmt.Println(ente.Error())
				return
			}
			var decrypted []byte
			if strings.HasSuffix(sha1sfile, ".txt") == false {
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake != nil {
					fmt.Println(ake.Error())
					return
				}
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				decrypted = make([]byte, len(ent))
				stream.XORKeyStream(decrypted, ent)
				if strings.HasSuffix(sha1sfile, ".zflat") {
					decrypted = wu.FlateDecode(nil, decrypted)
				}
			} else {
				decrypted = ent
			}
			ls := strings.Split(string(decrypted), "\n")
			for _, li := range ls {
				tiso := strings.Split(li, "\t")
				if len(tiso) == 2 {
					deam[tiso[0]] = tiso[1]
				}
			}
		}

		hd := wu.FolderExists(hashdir)
		fsham := []byte{}
		rt := time.Now()
		var nowcnt int
		GetFolderSha1(hashdir, hashdir, &fsham, &rt, &nowcnt, deam)
		if hd {
			if wu.FolderExists(hashdir) == false {
				hashdir = wu.AppDir()
			}
		}
		if sha1spwd != "" {
			fsham = wu.FlateEncode(nil, fsham, 9)
			if len(sha1spwd) != 16 {
				fmt.Println("password size should be 16 byte.")
				return
			}
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				fmt.Println(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			encrypted := make([]byte, len(fsham))
			stream.XORKeyStream(encrypted, fsham)
			ioutil.WriteFile(hashdir+IsoTimeFileName()+".sha1s.wu.zflat", encrypted, 0666)
		} else {
			ioutil.WriteFile(hashdir+IsoTimeFileName()+".sha1s.wu.txt", fsham, 0666)
		}
		fmt.Println("get sha1s ok.")
		return
	}
	if compressfile != "" {
		ctt, ctte := ioutil.ReadFile(compressfile)
		if ctte == nil {
			if sha1spwd != "" {
				ctt = wu.FlateEncode(nil, ctt, 9)
				if len(sha1spwd) != 16 {
					fmt.Println("password size should be 16 byte.")
					return
				}
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake != nil {
					fmt.Println(ake.Error())
					return
				}
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				encrypted := make([]byte, len(ctt))
				stream.XORKeyStream(encrypted, ctt)
				ioutil.WriteFile(compressfile+".zflat", encrypted, 0666)
			}
		} else {
			wpr(ctte)
		}
		dpr("压缩完毕")
		return
	}
	if compressdir != "" {
		cdirn := wu.PathName(compressdir)
		cdird := wu.GetPathDir(compressdir)
		zfp := cdird + cdirn + ".zip"
		wu.CompressDirToFile(compressdir, zfp, sha1spwd)
		dpr("compreess finish.")
		return
	}
	if verifydir != "" {
		deam := make(map[string]string, 0)
		if sha1sfile != "" {
			ent, ente := ioutil.ReadFile(sha1sfile)
			if ente != nil {
				fmt.Println(ente.Error())
				return
			}
			var decrypted []byte
			if strings.HasSuffix(sha1sfile, ".txt") == false {
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake != nil {
					fmt.Println(ake.Error())
					return
				}
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				decrypted = make([]byte, len(ent))
				stream.XORKeyStream(decrypted, ent)
				if strings.HasSuffix(sha1sfile, ".zflat") {
					decrypted = wu.FlateDecode(nil, decrypted)
				}
			} else {
				decrypted = ent
			}
			ls := strings.Split(string(decrypted), "\n")
			for _, li := range ls {
				tiso := strings.Split(li, "\t")
				if len(tiso) == 2 {
					deam[tiso[0]] = tiso[1]
				}
			}
		}

		if verifydir == "" {
			fmt.Println("verifydir empty error")
			return
		}

		verifydir = wu.StdDir(verifydir)
		testf, testfe := os.OpenFile(verifydir+"src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
		if testfe != nil {
			fmt.Println("Source folder create file error", testfe)
			return
		} else {
			testf.Close()
			os.Remove(verifydir + "src_test_create.sha1s.wu.zflat")
		}
		notsamebm := make(map[string]string, 0)
		newbm := make(map[string]string, 0)
		var notsameb, newb []byte
		rt := time.Now()
		var nowcnt int
		allfs := make(map[string]bool, 0)
		notsameb = append(notsameb, []byte("not same with old sha1s:\n")...)
		newb = append(newb, []byte("\n\n\nnews:\n")...)
		VerifyFolderSha1(verifydir, verifydir, notsamebm, newbm, &rt, &nowcnt, deam, allfs, nil)

		nsks := []string{}
		for k, _ := range notsamebm {
			nsks = append(nsks, k)
		}
		sort.Strings(nsks)
		for _, k := range nsks {
			notsameb = append(notsameb, []byte(k+"\t"+notsamebm[k]+"\n")...)
		}
		notsameb = append(notsameb, newb...)
		nks := []string{}
		for k, _ := range newbm {
			nks = append(nks, k)
		}
		sort.Strings(nks)
		for _, k := range nks {
			notsameb = append(notsameb, []byte(k+"\t"+newbm[k]+"\n")...)
		}
		olddels := []byte("\n\n\nonly in old:\n")
		notsameb = append(notsameb, olddels...)
		deamks := []string{}
		for k, _ := range deam {
			if allfs[k] == false {
				deamks = append(deamks, k)
			}
		}
		sort.Strings(deamks)
		for _, k := range deamks {
			notsameb = append(notsameb, []byte(k+"\t"+deam[k]+"\n")...)
		}
		bs1 := append(notsameb, newb...)
		bs1 = append(bs1, olddels...)
		rltm := IsoTimeFileName()
		ioutil.WriteFile(hashdir+rltm+".verified.wu.txt", bs1, 0666)
		if sha1spwd != "" {
			bs1 = wu.FlateEncode(nil, bs1, 9)
			if len(sha1spwd) != 16 {
				fmt.Println("password size should be 16 byte.")
				return
			}
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				fmt.Println(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			encrypted := make([]byte, len(bs1))
			stream.XORKeyStream(encrypted, bs1)
			ioutil.WriteFile(hashdir+rltm+".verified.wu.zflat", encrypted, 0666)
		}
		fmt.Println("verify folder sha1s ok.")
		return
	}
	if extractprefix != "" {
		prexs := []string{}
		if sha1sfile != "" {
			ent, ente := ioutil.ReadFile(sha1sfile)
			if ente != nil {
				fmt.Println(ente.Error())
				return
			}
			var decrypted []byte
			if strings.HasSuffix(sha1sfile, ".txt") == false {
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake != nil {
					fmt.Println(ake.Error())
					return
				}
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				decrypted = make([]byte, len(ent))
				stream.XORKeyStream(decrypted, ent)
				if strings.HasSuffix(sha1sfile, ".zflat") {
					decrypted = wu.FlateDecode(nil, decrypted)
				}
			} else {
				decrypted = ent
			}
			ls := strings.Split(string(decrypted), "\n")
			for _, li := range ls {
				tiso := strings.Split(li, "\t")
				if len(tiso) == 2 {
					if spre(tiso[0], extractprefix) {
						prexs = append(prexs, li[len(extractprefix):])
					}
				}
			}
		} else {
			fmt.Println("sha1sfile empty error")
			return
		}

		fsham := []byte(strings.Join(prexs, "\n"))
		rltm := IsoTimeFileName()
		if sha1spwd != "" {
			fsham = wu.FlateEncode(nil, fsham, 9)
			if len(sha1spwd2) > 0 {
				sha1spwd = sha1spwd2[len(sha1spwd2)-1]
			}
			if len(sha1spwd) != 16 {
				fmt.Println("password size should be 16 byte.")
				return
			}
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				fmt.Println(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			encrypted := make([]byte, len(fsham))
			stream.XORKeyStream(encrypted, fsham)
			ioutil.WriteFile(rltm+".extract.sha1s.wu.zflat", encrypted, 0666)
		} else {
			ioutil.WriteFile(rltm+".extract.sha1s.wu.txt", fsham, 0666)
		}
		fmt.Println("extract ok.")
		return
	}

	if sha1sfile != "" {
		if len(sha1spwd) != 16 {
			fmt.Println("password size should be 16 byte.")
			return
		}
		ent, ente := ioutil.ReadFile(sha1sfile)
		if ente != nil {
			fmt.Println(ente.Error())
			return
		}
		ak, ake := aes.NewCipher([]byte(sha1spwd))
		if ake != nil {
			fmt.Println(ake.Error())
			return
		}
		stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
		decrypted := make([]byte, len(ent))
		stream.XORKeyStream(decrypted, ent)
		if strings.HasSuffix(sha1sfile, ".zflat") {
			decrypted = wu.FlateDecode(nil, decrypted)
		}
		ioutil.WriteFile(sha1sfile+".txt", decrypted, 0666)
		fmt.Println("decrypt ok.")
		return
	}
	if cleandir != "" {
		var fs, ds []string
		wu.GetDirAllFilesAndDirs(cleandir, &fs, &ds)
		needcfs, needcds := getBackupDirCleanFiles(cleandir+"wubkignore.rules", fs, ds, []string{cleandir})
		for _, fp := range needcfs {
			if strings.HasSuffix(fp, ".wu.txt") || strings.HasSuffix(fp, ".wu") {
				continue
			}
			os.Remove(fp)
			dpr("cleandir file", fp)
		}
		for _, fp := range needcds {
			os.RemoveAll(fp)
			dpr("cleandir", fp)
		}
		return
	}
	if cleandirtest != "" {
		var fs, ds []string
		wu.GetDirAllFilesAndDirs(cleandirtest, &fs, &ds)
		needcfs, needcds := getBackupDirCleanFiles(cleandirtest+"wubkignore.rules", fs, ds, []string{cleandirtest})
		fmt.Println("tested files for delete:")
		for _, fp := range needcfs {
			if strings.HasSuffix(fp, ".wu.txt") || strings.HasSuffix(fp, ".wu") {
				continue
			}
			fmt.Println(fp)
		}
		fmt.Println("tested dirs for delete:")
		for _, fp := range needcds {
			fmt.Println(fp)
		}
		return
	}

	var fs, ds []string
	wu.GetDirAllFilesAndDirs(src, &fs, &ds)
	totalcount = len(fs)
	needcfs, needcds := getBackupDirCleanFiles(src+"wubkignore.rules", fs, ds, []string{src})
	for _, fp := range needcfs {
		needcfsm[fp] = true
	}
	for _, fp := range needcds {
		needcdsm[fp] = true
	}
	hostdirsm[src] = true
	rt := time.Now()
	srcam := make(map[string]string, 0)
	taram := make(map[string]string, 0)
	if srcaesfile != "" {
		ent, ente := ioutil.ReadFile(srcaesfile)
		if ente != nil {
			wpr(ente.Error())
			return
		}
		var decrypted []byte
		if strings.HasSuffix(taraesfile, ".txt") == false {
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				wpr(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			decrypted = make([]byte, len(ent))
			stream.XORKeyStream(decrypted, ent)
			if strings.HasSuffix(srcaesfile, ".zflat") {
				decrypted = wu.FlateDecode(nil, decrypted)
			}
		} else {
			decrypted = ent
		}
		ls := strings.Split(string(decrypted), "\n")
		for _, li := range ls {
			tiso := strings.Split(li, "\t")
			if len(tiso) == 2 {
				tiso[0] = tiso[0][len(src):]
				srcam[tiso[0]] = tiso[1]
			}
		}
	}
	if taraesfile != "" {
		ent, ente := ioutil.ReadFile(taraesfile)
		if ente != nil {
			wpr(ente.Error())
			return
		}
		var decrypted []byte
		if strings.HasSuffix(taraesfile, ".txt") == false {
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake != nil {
				wpr(ake.Error())
				return
			}
			stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
			decrypted = make([]byte, len(ent))
			stream.XORKeyStream(decrypted, ent)
			if strings.HasSuffix(taraesfile, ".zflat") {
				decrypted = wu.FlateDecode(nil, decrypted)
			}
		} else {
			decrypted = ent
		}
		ls := strings.Split(string(decrypted), "\n")
		for _, li := range ls {
			tiso := strings.Split(li, "\t")
			if len(tiso) == 2 {
				tiso[0] = tiso[0][len(src):]
				taram[tiso[0]] = tiso[1]
			}
		}
	}
	var bck bool = sha1check
	if bimerge {
		bck = false
	}
	var srcab, tarab []byte
	if sha1check {
		_, ake := aes.NewCipher([]byte(sha1spwd))
		if ake != nil {
			wpr(ake.Error())
		}
	}
	if src == "" {
		wpr("source is empty")
		return
	}
	if tar == "" {
		wpr("taeget is empty")
		return
	}
	setlogroot(tar)

	if bimerge {
		if overwritenewer {
			wpr("bimerge overwritenewer conflict error")
			return
		}
	}
	var tarnoisr []string
	var targetmodgreatthansrc []string
	if sha1spwd != "" {
		if len(sha1spwd) != 16 {
			wpr("password size should be 16 byte.")
			return
		}
	}

	// os.MkdirAll(src+"log", 0666)
	// testf, testfe := os.OpenFile(src+"/wu_src_test_create.sha1s.wu.zflat", os.O_CREATE|os.O_RDWR, 0666)
	// if testfe != nil {
	// 	wpr("Source folder create file error", testfe)
	// 	return
	// } else {
	// 	testf.Close()
	// 	os.Remove(src + "/wu_src_test_create.sha1s.wu.zflat")
	// }

	exclsrcpathres := []*regexp.Regexp{}
	for _, eps := range exclsrcpaths {
		re, ree := regexp.Compile(eps)
		if ree == nil {
			exclsrcpathres = append(exclsrcpathres, re)
		} else {
			exclsrcpathres = append(exclsrcpathres, nil)
		}
	}
	BackupFolder(wu.AbsDir(src), wu.AbsDir(tar), wu.AbsDir(src), tar, bimerge, bck, overwritenewer, &rt, srcam, taram, &srcab, &tarab, &targetmodgreatthansrc, exclsrcpaths, exclsrcpathres, nowubkf, cttcmp, timemin, timemax)
	rltm := IsoTimeFileName()
	dotarnoisr := false
	if bimerge {
		var srcab, tarab []byte
		BackupFolder(wu.AbsDir(tar), wu.AbsDir(src), wu.AbsDir(tar), wu.AbsDir(src), bimerge, sha1check, overwritenewer, &rt, srcam, taram, &srcab, &tarab, &targetmodgreatthansrc, exclsrcpaths, exclsrcpathres, nowubkf, cttcmp, timemin, timemax)
		rltm = IsoTimeFileName()
	} else if cleantarget {
		var tfs, tds []string
		wu.GetDirAllFilesAndDirs(tar, &tfs, &tds)
		for _, da := range tds {
			srcpa := src + da[len(tar):]
			if needcdsm[srcpa] == true || wu.FolderExists(srcpa) == false {
				if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
					rt = time.Now()
					fmt.Println("deleting no in source", da)
				}
				dpr("removeall path", da)
				os.RemoveAll(da)
			}
		}

		for _, fa := range tfs {
			srcpa := src + fa[len(tar):]
			if needcfsm[srcpa] == true || wu.FileExists(srcpa) == false {
				if time.Now().UnixMilli()-rt.UnixMilli() > 3000 {
					rt = time.Now()
					fmt.Println("deleting no in source", fa)
				}
				dpr("remove path", fa)
				os.Remove(fa)
			}
		}
	} else {
		dotarnoisr = true
	}
	if sha1check {
		if wu.FolderExists(src) == false {
			src = wu.AppDir() + rltm + "src/"
		}
		if wu.FolderExists(tar) == false {
			tar = wu.AppDir() + rltm + "tar/"
		}
		//os.MkdirAll(src+"log", 0666)
		//os.MkdirAll(tar+"log", 0666)
		if sha1spwd != "" {
			srcab = wu.FlateEncode(nil, srcab, 9)
			ak, ake := aes.NewCipher([]byte(sha1spwd))
			if ake == nil {
				stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
				encrypted := make([]byte, len(srcab))
				stream.XORKeyStream(encrypted, srcab)
				ioutil.WriteFile(src+"/wu_"+rltm+"src.sha1s.wu.zflat", encrypted, 0666)
			} else {
				wpr(ake.Error())
			}
			{
				tarab = wu.FlateEncode(nil, tarab, 9)
				ak, ake := aes.NewCipher([]byte(sha1spwd))
				if ake == nil {
					stream := cipher.NewCTR(ak, make([]byte, ak.BlockSize()))
					encrypted := make([]byte, len(tarab))
					stream.XORKeyStream(encrypted, tarab)
					ioutil.WriteFile(tar+"/wu_"+rltm+"tar.sha1s.wu.zflat", encrypted, 0666)
				} else {
					wpr(ake.Error())
				}
			}
		} else {
			ioutil.WriteFile(src+"/wu_"+rltm+"src.sha1s.wu.txt", srcab, 0666)
			ioutil.WriteFile(tar+"/wu_"+rltm+"tar.sha1s.wu.txt", tarab, 0666)
		}
	}

	if len(targetmodgreatthansrc) > 0 {
		//os.MkdirAll(src+"/wu_", 0666)
		logpa := tar + "/wu_target_newer_than_source_files" + rltm + ".wu.log"
		ioutil.WriteFile(logpa, []byte("src:"+src+"\ttar:"+tar+"\n"+strings.Join(targetmodgreatthansrc, "\n")), 0666)
		fmt.Println("目标新些数", len(targetmodgreatthansrc), "已经写入", logpa)
	}

	if dotarnoisr == true {
		sitcur := 0
		sitttcnt := len(fs)
		GetOnllyInTarget(tar, tar, src, &tarnoisr, &rt, &sitcur, &sitttcnt)
		if len(tarnoisr) > 0 {
			//os.MkdirAll(src+"/wu_", 0666)
			logpa := src + "/wu_only_in_target_files_" + rltm + ".wu.log"
			ioutil.WriteFile(logpa, []byte("src:"+src+"\ttar:"+tar+"\n"+strings.Join(tarnoisr, "\n")), 0666)
			fmt.Println("目标中才有", len(tarnoisr), "已经写入", logpa)
		}
	}
}

func xuetutu2mdxsrc(dir string, mdxsrcpa string) {
	mdxsrcf, _ := os.OpenFile(mdxsrcpa, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	m := make(map[string]string)
	m2 := make(map[string]int)
	n := 0
	xuetutu2mdxsub(dir, mdxsrcf, m, m2, n)
	for k, v := range m {
		if len(v) < 256*1024 {
			mdxsrcf.Write(U1("书籍-" + k + "-" + Is(m2[k]+1) + "\n"))
			mdxsrcf.Write(U1(m[k]))
			mdxsrcf.Write(U1{'\r', '\n', '<', '/', '>', '\r', '\n'})
			m[k] = ""
		}
	}
	zml := " \r\n"
	var ks []s
	for k, _ := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		zml += "<div><a href='entry://书籍-" + k + "-1'>书籍-" + k + "-1'</a></div>\n"
	}
	zml += "\r\n</>\r\n"
	mdxsrcf.Write(U1(zml))
	mdxsrcf.Close()
}

var re0 = regexp.MustCompile(`(?ism)<title[^>]*>(.*?)</title>`)
var re1 = regexp.MustCompile(`(?ism)<h1[^>]*>(.*?)</h1>`)
var re2 = regexp.MustCompile(`(?ism)<ul>(.*?)</ul>`)
var re3 = regexp.MustCompile(`(?ism)(<div class="c" itemprop="description">.*?</div>)`)
var re4 = regexp.MustCompile(`(?ism)(<div class="soft_con_fenlei" id="mtab">.*?[.]js"></script></div>)`)
var re5 = regexp.MustCompile(`(?ism)(<div class="detail">.*?</div>\s+</div>)`)
var re6 = regexp.MustCompile(`(?ism)(<div class="post_content" id="paragraph">.*?</div>)\r\n\s*<div class="nextxx">`)

func xuetutu2mdxsub(dir string, mdxsrcf *os.File, m map[string]string, m2 map[string]int, cnt int) {
	dis, die := os.ReadDir(dir)
	dna := dina(dir)
	if die == nil {
		for _, di := range dis {
			if di.IsDir() {
				xuetutu2mdxsub(dir+"/"+di.Name(), mdxsrcf, m, m2, cnt)
			} else {
				if strings.HasSuffix(di.Name(), ".html") && regexp.MustCompile("[0-9]{3,}[.]html$").MatchString(di.Name()) {
					ctt := fir(dir + "/" + di.Name())
					if zi(ctt, "<title>") != -1 && zi(ctt, "404错误") == -1 && zi(ctt, "<h1") != -1 {
						ma1 := re1.FindAllSubmatchIndex(ctt, 1)
						ma2 := re2.FindAllSubmatchIndex(ctt, 1)
						ma3 := re3.FindAllSubmatchIndex(ctt, 1)
						var ma4, ma5, ma6 [][]int
						if len(ma3) == 0 {
							ma4 = re4.FindAllSubmatchIndex(ctt, 1)
							if len(ma4) == 0 {
								ma5 = re5.FindAllSubmatchIndex(ctt, 1)
								if len(ma5) == 0 {
									ma6 = re6.FindAllSubmatchIndex(ctt, 1)
									if len(ma6) > 0 {
										ma2 = regexp.MustCompile(`(?ism)(<div class="info clearfix">.*?\n\s*</div>)\s*\n`).FindAllSubmatchIndex(ctt, 1)
									}
								}
							}
						}
						if len(ma1) > 0 && len(ma2) > 0 && (len(ma3) > 0 || len(ma4) > 0 || len(ma5) > 0 || len(ma6) > 0) {
							cnt += 1
							diupre := xuetutu_dirname_to_url_prefix(dna)
							var link string
							if diupre == "" {
								if spre(di.Name(), "http") {
									link = urldec(di.Name())
									if cnt%2000 == 0 {
										//fmt.Println("decode url", link)
									}
								} else {
									fmt.Println("error", dir+"/"+di.Name(), len(ma1), len(ma2), len(ma3))
								}
							} else {
								link = xuetutu_dirname_to_url_prefix(dna) + di.Name()
							}
							if link != "" {
								tit := ztrs(ctt[ma1[0][2]:ma1[0][3]])
								tit = zr(tit, U1{'\t'}, U1(""))
								tit = zr(tit, U1{'\r'}, U1(""))
								tit = zr(tit, U1{'\n'}, U1(""))
								if len(tit) == 0 || tit[0] == '<' {
									ma0 := re0.FindAllSubmatchIndex(ctt, 1)
									if len(ma1) > 0 {
										tit = ztrs(ctt[ma0[0][2]:ma0[0][3]])
										if zi(tit, U1{'_'}) != -1 {
											//tit = tit[:zli(tit, U1{'_'})]
										}
									} else {
										tit = nil
									}
								}
								if len(tit) > 0 {
									mdxsrcf.Write(tit)
									mdxsrcf.Write(U1{'\r', '\n'})
									if dna == "." || dna == "其它" {
										dna = link
										pi := sli(dna, "/")
										if pi != -1 {
											dna = dna[:pi]
											pi = sli(dna, "/")
											if pi != -1 {
												dna = dna[pi+1:]
											}
										}
									}
									mdxsrcf.Write(U1(`<div><a href='` + link + `'>` + link + `</a></div>`))
									mdxsrcf.Write(ztrs(ctt[ma2[0][2]:ma2[0][3]]))
									mdxsrcf.Write(U1{'\r', '\n'})
									if len(ma3) > 0 {
										mdxsrcf.Write(ztrs(ctt[ma3[0][2]:ma3[0][3]]))
									} else if len(ma4) > 0 {
										jj := s(ztrs(ctt[ma4[0][2]:ma4[0][3]]))
										jj = sra(jj, `<div class="soft_con_neirong">`, "")
										jj = srxrpa(jj, "[ \t]{2,}", " ")
										mdxsrcf.Write(U1(jj))
									} else if len(ma5) > 0 {
										jj := s(ztrs(ctt[ma5[0][2]:ma5[0][3]]))
										jj = srxrpa(jj, "([ \t]*\n[ \t]*){2,}", "\n")
										mdxsrcf.Write(U1(jj))
									} else if len(ma6) > 0 {
										jj := s(ztrs(ctt[ma6[0][2]:ma6[0][3]]))
										jj = srxrpa(jj, "([ \t]*\n[ \t]*){2,}", "\n")
										mdxsrcf.Write(U1(jj))
									}
									mdxsrcf.Write(U1{'\r', '\n', '<', '/', '>', '\r', '\n'})
									m[dna] += "<div><a href='entry://" + s(tit) + "'>" + s(tit) + "</a> <a href='" + link + "'>" + link + "</a></div>\n"
									if len(m[dna]) >= 256*1024 {
										//fmt.Println("列表", "书籍-"+dna+"-"+Is(m2[dna]+1))
										mdxsrcf.Write(U1("书籍-" + dna + "-" + Is(m2[dna]+1) + "\n"))
										mdxsrcf.Write(U1(m[dna]))
										mdxsrcf.Write(U1{'\r', '\n', '<', '/', '>', '\r', '\n'})
										m2[dna] += 1
										m[dna] = ""
									}
									if cnt%5 == 0 {
										//fmt.Println(cnt, s(tit), link, dna)
										//break
									}
								}
							}
						} else {
							fmt.Println("error", dir+"/"+di.Name(), len(ma1), len(ma2), len(ma3))
						}
					}
				}
			}
		}
	}
}

func xuetutu_dirname_to_url_prefix(dirname string) string {
	switch dirname {
	case "机械书籍":
		return "http://www.bzfxw.com/soft/sort011/sort040/"
	case "金属工艺":
		return "http://www.bzfxw.com/soft/sort011/JINSHU/"
	case "工业自动化":
		return "http://www.bzfxw.com/soft/sort011/zdh/"
	case "建筑书籍":
		return "http://www.bzfxw.com/soft/sort011/sort038/"
	case "道路桥梁":
		return "http://www.bzfxw.com/soft/sort011/luqiao/"
	case "室内设计书籍":
		return "http://www.bzfxw.com/soft/sort011/snsj/"
	case "化工书籍":
		return "http://www.bzfxw.com/soft/sort011/sort022/"
	case "石油书籍":
		return "http://www.bzfxw.com/soft/sort011/kexue/"
	case "化学书籍":
		return "http://www.bzfxw.com/soft/sort011/huaxue/"
	case "钢铁冶金":
		return "http://www.bzfxw.com/soft/sort011/GTYJ/"
	case "煤矿矿产书籍":
		return "http://www.bzfxw.com/soft/sort011/MeiTan/"
	case "地质书籍":
		return "http://www.bzfxw.com/soft/sort011/dizhi/"
	case "材料书籍":
		return "http://www.bzfxw.com/soft/sort011/CaiLiao/"
	case "电力电气":
		return "http://www.bzfxw.com/soft/sort011/vlaveinfo/"
	case "电子信息":
		return "http://www.bzfxw.com/soft/sort011/DianZi/"
	case "计算机与网络":
		return "http://www.bzfxw.com/soft/sort011/jisuanji/"
	case "水利工程":
		return "http://www.bzfxw.com/soft/sort011/ShuiLi/"
	case "环境工程":
		return "http://www.bzfxw.com/soft/sort011/NYHJ/"
	case "能源书籍":
		return "http://www.bzfxw.com/soft/sort011/NengYuan/"
	case "汽车书籍":
		return "http://www.bzfxw.com/soft/sort011/QiChe/"
	case "交通运输":
		return "http://www.bzfxw.com/soft/sort011/jiaotong/"
	case "铁路书籍":
		return "http://www.bzfxw.com/soft/sort011/tielu/"
	case "医药书籍":
		return "http://www.bzfxw.com/soft/sort011/YIYAO/"
	case "健康养生":
		return "http://www.bzfxw.com/soft/sort011/jiankang/"
	case "生物学书籍":
		return "http://www.bzfxw.com/soft/sort011/shengwu/"
	case "船舶书籍":
		return "http://www.bzfxw.com/soft/sort011/ChuanBo/"
	case "海洋书籍":
		return "http://www.bzfxw.com/soft/sort011/haiyang/"
	case "航空航天书籍":
		return "http://www.bzfxw.com/soft/sort011/HangKong/"
	case "家电数码":
		return "http://www.bzfxw.com/soft/sort011/jdsm/"
	case "纺织书籍":
		return "http://www.bzfxw.com/soft/sort011/fangzhi/"
	case "轻工、手工业":
		return "http://www.bzfxw.com/soft/sort011/qinggong/"
	case "食品书籍":
		return "http://www.bzfxw.com/soft/sort011/ShiPin/"
	case "农业书籍":
		return "http://www.bzfxw.com/soft/sort011/nongye/"
	case "林业书籍":
		return "http://www.bzfxw.com/soft/sort011/linye/"
	case "计量书籍":
		return "http://www.bzfxw.com/soft/sort011/JILIANG/"
	case "管理书籍":
		return "http://www.bzfxw.com/soft/sort011/QYGL/"
	case "职场人生":
		return "http://www.bzfxw.com/soft/sort011/zhichang/"
	case "心理学书籍":
		return "http://www.bzfxw.com/soft/sort011/xinlixue/"
	case "自然科学":
		return "http://www.bzfxw.com/soft/sort011/ZRKX/"
	case "力学书籍":
		return "http://www.bzfxw.com/soft/sort011/lixue/"
	case "物理学书籍":
		return "http://www.bzfxw.com/soft/sort011/wuli/"
	case "数学书籍":
		return "http://www.bzfxw.com/soft/sort011/shuxue/"
	case "气象与灾害":
		return "http://www.bzfxw.com/soft/sort011/qixiangzaihai/"
	case "安全工程":
		return "http://www.bzfxw.com/soft/sort011/anquan/"
	case "测绘工程":
		return "http://www.bzfxw.com/soft/sort011/cehui/"
	case "地球地理学":
		return "http://www.bzfxw.com/soft/sort011/dili/"
	case "生活百科":
		return "http://www.bzfxw.com/soft/sort011/baike/"
	case "文学艺术":
		return "http://www.bzfxw.com/soft/sort011/WenXue/"
	case "教育学习":
		return "http://www.bzfxw.com/soft/sort011/jyxx/"
	case "历史传记":
		return "http://www.bzfxw.com/soft/sort011/LiShi/"
	case "国学古籍":
		return "http://www.bzfxw.com/soft/sort011/guoxue/"
	case "经济金融":
		return "http://www.bzfxw.com/soft/sort011/JINGJI/"
	case "产品设计":
		return "http://www.bzfxw.com/soft/sort011/sheji/"
	case "名人文集全书":
		return "http://www.bzfxw.com/soft/sort011/wenji/"
	case "期刊杂志":
		return "http://www.bzfxw.com/soft/sort011/zazhi/"
	case "综合书籍":
		return "http://www.bzfxw.com/soft/sort011/ZongHe/"
	case "行业标准-电气电力":
		return "http://www.bzfxw.com/soft/sort055/sort063/"
	case "行业标准-电子信息":
		return "http://www.bzfxw.com/soft/sort055/sort053/"
	case "行业标准-通信标准":
		return "http://www.bzfxw.com/soft/sort055/tongxin/"
	case "行业标准-汽车标准":
		return "http://www.bzfxw.com/soft/sort055/sort084/"
	case "行业标准-铁路标准":
		return "http://www.bzfxw.com/soft/sort055/sort088/"
	case "行业标准-船舶标准":
		return "http://www.bzfxw.com/soft/sort055/sort058/"
	case "行业标准-煤矿标准":
		return "http://www.bzfxw.com/soft/sort055/sort086/"
	case "行业标准-能源标准":
		return "http://www.bzfxw.com/soft/sort055/nengyuan/"
	case "行业标准-地质标准":
		return "http://www.bzfxw.com/soft/sort055/dizhi/"
	case "行业标准-环保标准":
		return "http://www.bzfxw.com/soft/sort055/huanbao/"
	case "行业标准-纺织标准":
		return "http://www.bzfxw.com/soft/sort055/sort061/"
	case "行业标准-轻工标准":
		return "http://www.bzfxw.com/soft/sort055/44116486/"
	case "行业标准-家用电器":
		return "http://www.bzfxw.com/soft/sort055/sort045/"
	case "行业标准-水利标准":
		return "http://www.bzfxw.com/soft/sort055/sort067/"
	case "行业标准-林业标准":
		return "http://www.bzfxw.com/soft/sort055/linye/"
	case "行业标准-土地测绘":
		return "http://www.bzfxw.com/soft/sort055/cehui/"
	case "行业标准-公共安全标准":
		return "http://www.bzfxw.com/soft/sort055/GAXF/"
	case "行业标准-消防标准":
		return "http://www.bzfxw.com/soft/sort055/xf/"
	case "行业标准-交通标准":
		return "http://www.bzfxw.com/soft/sort055/sort065/"
	case "行业标准-劳动安全":
		return "http://www.bzfxw.com/soft/sort055/LD/"
	case "行业标准-应急管理行业标准":
		return "http://www.bzfxw.com/soft/sort055/yj/"
	case "行业标准-质量管理":
		return "http://www.bzfxw.com/soft/sort055/sort054/"
	case "行业标准-检验检疫":
		return "http://www.bzfxw.com/soft/sort055/beyond/"
	case "行业标准-认证认可标准":
		return "http://www.bzfxw.com/soft/sort055/rb/"
	case "行业标准-医药卫生":
		return "http://www.bzfxw.com/soft/sort055/sort057/"
	case "行业标准-烟草标准":
		return "http://www.bzfxw.com/soft/sort055/sort090/"
	case "行业标准-核工业标准":
		return "http://www.bzfxw.com/soft/sort055/HGYBZ/"
	case "行业标准-航空航天民航":
		return "http://www.bzfxw.com/soft/sort055/HKBZ/"
	case "行业标准-包装物流":
		return "http://www.bzfxw.com/soft/sort055/sort062/"
	case "行业标准-海洋标准":
		return "http://www.bzfxw.com/soft/sort055/haiyang/"
	case "行业标准-文体教育":
		return "http://www.bzfxw.com/soft/sort055/sort056/"
	case "行业标准-广播影视":
		return "http://www.bzfxw.com/soft/sort055/GBYS/"
	case "行业标准-旅游标准":
		return "http://www.bzfxw.com/soft/sort055/ly/"
	case "行业标准-地震标准":
		return "http://www.bzfxw.com/soft/sort055/dzbz/"
	case "行业标准-气象标准":
		return "http://www.bzfxw.com/soft/sort055/qixiang/"
	case "行业标准-稀土标准":
		return "http://www.bzfxw.com/soft/sort055/XB/"
	case "行业标准-金融标准":
		return "http://www.bzfxw.com/soft/sort055/jr/"
	case "行业标准-密码行业标准":
		return "http://www.bzfxw.com/soft/sort055/mm/"
	case "行业标准-国内贸易行业标准":
		return "http://www.bzfxw.com/soft/sort055/sb/"
	case "行业标准-供销合作行业标准":
		return "http://www.bzfxw.com/soft/sort055/gh/"
	case "行业标准-合格评定":
		return "http://www.bzfxw.com/soft/sort055/CNAS/"
	case "行业标准-民政标准":
		return "http://www.bzfxw.com/soft/sort055/mz/"
	case "行业标准-邮政标准":
		return "http://www.bzfxw.com/soft/sort055/yz/"
	case "行业标准-海关行业标准":
		return "http://www.bzfxw.com/soft/sort055/sihu/"
	case "行业标准-新闻出版行业标准":
		return "http://www.bzfxw.com/soft/sort055/cy/"
	case "行业标准-其他标准":
		return "http://www.bzfxw.com/soft/sort055/sort066/"
	case "论文":
		return "http://www.bzfxw.com/p/"
	}
	return ""
}

func filesha1cmp(file1, file2 string) string {
	ctt1 := fir(file1)
	ctt2 := fir(file2)
	lis1 := ssp(s(ctt1), "\n")
	lis2 := ssp(s(ctt2), "\n")
	sha1m1 := make(map[string]string)
	sha1m2 := make(map[string]string)
	for _, li := range lis1 {
		tbs := ssp(li, "\t")
		if len(tbs) >= 2 {
			sha1m1[tbs[0]] = tbs[1]
		}
	}
	for _, li := range lis2 {
		tbs := ssp(li, "\t")
		if len(tbs) >= 2 {
			sha1m2[tbs[0]] = tbs[1]
		}
	}
	//移除一样的
	samekeys := []string{}
	for k, v := range sha1m1 {
		if v == sha1m2[k] {
			samekeys = append(samekeys, k)
			delete(sha1m2, k)
		}
	}
	for _, key := range sha1m1 {
		delete(sha1m1, key)
	}
	//1在2中没有
	notin2 := []string{}
	for k, _ := range sha1m1 {
		_, be := sha1m2[k]
		if be == false {
			notin2 = append(notin2, k)
		}
	}
	sort.Strings(notin2)
	//2在1中没有
	notin1 := []string{}
	for k, _ := range sha1m2 {
		_, be := sha1m1[k]
		if be == false {
			notin1 = append(notin1, k)
		}
	}
	sort.Strings(notin1)
	//内容不一样
	cttnotsame := []string{}
	for k, v := range sha1m2 {
		v1, be := sha1m1[k]
		if be && v != v1 {
			cttnotsame = append(cttnotsame, k)
		}
	}
	sort.Strings(cttnotsame)
	result := "1在2中没有:\n" + strings.Join(notin2, "\n") + "\n"
	result += "2在1中没有:\n" + strings.Join(notin1, "\n") + "\n"
	result += "内容不一样:\n" + strings.Join(cttnotsame, "\n") + "\n"
	savename := "sha1files_compare_reuslt_" + nowfnt() + ".txt"
	dpr("保存到文件:", savename)
	ff, _ := os.OpenFile(savename, os.O_CREATE|os.O_TRUNC, 0666)
	ff.Write(U1(result))
	ff.Close()
	return result
}

func dircmp(dir1, dir2 string) string {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	sha1m1 := make(map[string]string)
	sha1m2 := make(map[string]string)
	DirSha1(dir1, sha1m1)
	DirSha1(dir2, sha1m2)
	//移除一样的
	samekeys := []string{}
	for k, v := range sha1m1 {
		if v == sha1m2[k] {
			samekeys = append(samekeys, k)
			delete(sha1m2, k)
		}
	}
	for _, key := range samekeys {
		delete(sha1m1, key)
	}
	//1在2中没有
	notin2 := []string{}
	for k, _ := range sha1m1 {
		_, be := sha1m2[k]
		if be == false {
			notin2 = append(notin2, k)
		}
	}
	sort.Strings(notin2)
	//2在1中没有
	notin1 := []string{}
	for k, _ := range sha1m2 {
		_, be := sha1m1[k]
		if be == false {
			notin1 = append(notin1, k)
		}
	}
	sort.Strings(notin1)
	//内容不一样
	cttnotsame := []string{}
	for k, v := range sha1m2 {
		v1, be := sha1m1[k]
		if be && v != v1 {
			cttnotsame = append(cttnotsame, k)
		}
	}
	sort.Strings(cttnotsame)
	result := "1在2中没有:\n" + strings.Join(notin2, "\n") + "\n"
	result += "2在1中没有:\n" + strings.Join(notin1, "\n") + "\n"
	result += "内容不一样:\n" + strings.Join(cttnotsame, "\n") + "\n"
	savename := "sha1files_compare_reuslt_" + nowfnt() + ".txt"
	dpr("保存到文件:", savename)
	ff, _ := os.OpenFile(savename, os.O_CREATE|os.O_TRUNC, 0666)
	ff.Write(U1(result))
	ff.Close()
	return result
}

func HandleUpload() {
	http.HandleFunc("/upload/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var upsearchword string
		reader, err := r.MultipartReader()
		if err == nil {
			metadata, err := reader.NextPart()
			if err != nil {
				log.Println("get metadata part error: ", err.Error())
				goto upshowlist
			}
			dataCache := make([]byte, 4*1024)
			n, err := metadata.Read(dataCache)
			if err != nil && err != io.EOF {
				log.Println("read meta data error. ", err.Error())
				goto upshowlist
			}
			if metadata.FormName() == "upsearchword" {
				upsearchword = strings.Trim(string(dataCache[:n]), " \r\n\t")
			} else if metadata.FormName() == "updelfile" {
				updelfile := strings.Trim(string(dataCache[:n]), " \r\n\t")
				os.Remove("upload/" + updelfile)
				w.Write(U1("删除成功"))
				return
			} else {
				savename := metadata.FileName()
				os.MkdirAll("upload", 0666)
				f8, _ := os.OpenFile("upload/"+savename, os.O_TRUNC|os.O_CREATE|os.O_WRONLY, 0666)
				buf := make([]byte, 256*1024)
				for {
					n, err := metadata.Read(buf)
					dpr("read", n, err)
					if n == 0 {
						break
					}
					_, err = f8.Write(buf[:n])
					if err != nil {
						log.Println("write file error. ", err.Error())
						break
					}
				}
				f8.Close()
			}
		}
	upshowlist:
		downfile := r.URL.Query().Get("down")

		if downfile != "" {
			downfile = fnstd(downfile)
			w.Header().Set("Content-Type", "application/octet-stream")
			Range := r.Header.Get("Range")
			ff, ffe := os.OpenFile("upload/"+downfile, os.O_RDONLY, 0666)
			if ffe == nil {
				buf := make([]byte, 512*1024)
				endpos, _ := ff.Seek(0, os.SEEK_END)
				ff.Seek(0, os.SEEK_SET)
				if Range == "" {
					w.Header().Set("Content-Range", "bytes 0-"+ds(endpos)+"/"+ds(endpos))
					w.Header().Set("Content-Length", ds(endpos))
				} else {
					Range = Range[strings.Index(Range, "=")+1:]
					RangeLis := strings.Split(Range, "-")
					RangeStart := sd(RangeLis[0])
					RangeEnd := sd(RangeLis[1])
					ff.Seek(RangeStart, os.SEEK_SET)
					w.Header().Set("Content-Range", "bytes "+ds(RangeStart)+"-"+ds(RangeEnd)+"/"+ds(endpos))
					w.Header().Set("Content-Length", ds(RangeEnd-RangeStart))
				}
				w.Header().Set("Content-Disposition", "attachment;filename="+downfile)
				totalwcnt := int64(0)
				for i := int64(0); i < endpos; i += 512 * 1024 {
					rdn := int64(512 * 1024)
					if endpos-i < 512*1024 {
						rdn = endpos - i
					}
					rrdn, rdne := ff.Read(buf[:rdn])
					if rrdn > 0 {
						totalwcnt += int64(rrdn)
						w.Write(buf[:rrdn])
					}
					if rdne != nil {
						break
					}
				}
				ff.Close()
				w.Write(U1("成功"))
				return
			}
		}
		var oldsharefile string
		dirs, _ := os.ReadDir("upload")
		searchre, _ := regexp.Compile(upsearchword)
		for _, di := range dirs {
			if upsearchword == "" || searchre != nil && searchre.MatchString(di.Name()) {
				oldsharefile += "<div><a href='/upload/?down=" + di.Name() + "' >" + di.Name() + `</a>&nbsp;&nbsp;<button onclick='updelfile("` + di.Name() + `",this)'>删除</button></div>`
			}
		}
		pagectt := `<!DOCTYPE html>
<html>
<head>
<title>Upload</title>
<meta charset="UTF-8">
<style>

</style>
<script type='text/javascript'>
` + jsutil + `</script>
</head>
<body>
<div><h3>Upload&nbsp;&nbsp;<a href="javascript:document.location.href='/upload'">刷新</a></h3></div>
<script type="text/javascript">
function updelfile(file,pa) {
post("/upload/",{"updelfile":file},function(result){
	alert(result);
	document.location.href='/upload';
});
}
</script>
<div>
<form id="sform" action="/upload/" method="post" enctype="multipart/form-data"  >
<div><input type="file" name="upfile" placeholder="选择文件"/></div>
</div>
<button onclick="search()"  style="font-size:18pt;" >上传</button>
<script type="text/javascript">
function search(){
d("sform").submit();
}
</script>
</form>
</div>
<div>搜索<form id="nsform" method='post' action='/upload/'  enctype="multipart/form-data"><input id='upsearchword' name='upsearchword' value='` + upsearchword + `' /><input type='submit' value='搜索' /></form></div>
<div>
` + oldsharefile + `
</div>
</body>
</html>
`
		w.Write([]byte(pagectt))
	})
}
