package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/runsys/wu"
)

var (
	winExecError = map[uint32]string{
		0:  "The system is out of memory or resources.",
		2:  "The .exe file is invalid.",
		3:  "The specified file was not found.",
		11: "The specified path was not found.",
	}
)

func getsevenzpath() string {
	if wu.FileExists("C:\\Program Files\\7-Zip\\7z.exe") {
		return "C:\\Program Files\\7-Zip\\7z.exe"
	} else if wu.FileExists("C:\\Program Files (x86)\\7-Zip\\7z.exe") {
		return "C:\\Program Files (x86)\\7-Zip\\7z.exe"
	} else {
		curdir := wu.CurDir()
		tooldir7z := curdir[0:strings.Index(curdir, "\\")+1] + "work\\" + "tool\\7-Zip\\7z.exe"
		if wu.FileExists(tooldir7z) {
			return tooldir7z
		}
	}
	return ""
}

func getdirgofiletime(dir string, lastmodt *time.Time) { //time.Time {
	if !(dir[len(dir)-1] == '/' || dir[len(dir)-1] == '\\') {
		dir += "/"
	}
	dirinfo, err := ioutil.ReadDir(dir)
	if err == nil {
		for _, di := range dirinfo {
			if di.IsDir() {
				getdirgofiletime(dir+di.Name(), lastmodt)
				// t1 := getdirgofiletime(dir+di.Name(), lastmodt)
				// if t1.Second() != 0 {
				// 	return t1
				// }
			} else {
				if strings.HasSuffix(di.Name(), ".go") {
					fstat, _ := os.Stat(dir + di.Name())
					if (*lastmodt).Before(fstat.ModTime()) {
						*lastmodt = fstat.ModTime()
						//return fstat.ModTime()
					}
				}
			}
		}
	}
	//return wu.TimeFromInt64(0)
}

func checkpkgneedupdate(pkgpath, pkg string) bool {
	//gopath, _ := os.LookupEnv("GOPATH")
	//gopath += "/src/"
	//https://api.github.com/repos/tinode/jsonco
	//"updated_at": "2020-08-08T01:23:56Z",
	pkgsub := pkg[strings.Index(pkg, "/")+1:]
	if spref(pkg, "github.com") && cnt(pkgsub, "/") >= 2 {
		pkgsub = regexp.MustCompile("(.*?/.*?)/.*").FindStringSubmatch(pkgsub)[1]
	}
	recheckupcnt := 0
	dpr("checkpkgneedupdate", checkpkgneedupdate, "pkgpath", pkgpath)
recheckup:
	ctt, _, _, httpcode, _ := wu.UrlGet("https://api.github.com/repos/"+pkgsub, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
	fmt.Println(pkg, "check update api url", httpcode, "https://api.github.com/repos/"+pkgsub)
	if httpcode == 200 {
		//wu.WriteFile("aaa.txt", ctt)
		cttstr := string(ctt)
		l1 := strings.Index(cttstr, "\"updated_at\":\"")
		cttstr = cttstr[l1+len("\"updated_at\":\""):]
		cttstr = cttstr[:strings.Index(cttstr, "Z")]
		t1 := wu.IsoTimeToTime(cttstr)

		var t2 time.Time
		//t2 :=
		//getdirgofiletime(pkgpath, &t2)
		wu.GetDirMaxModTimeExcl(pkgpath, pkgpath, &t2, regexp.MustCompile("^v[0-9]+$|.*[.]zip$|.*[.]tar.gz$|.*[.]exe$|^[a-zA-Z0-9_\\-]+$"))
		//P("github mod time", t1, "local mod time", t2)
		fmt.Println(pkg, "update at:", wu.ISOTime(t1), cttstr, "max file mod time:", wu.ISOTime(t2))
		dpr("pkg update", pkg, "max file time", t2, "last ver time", t1)
		if t1.After(t2) {
			if pamt(pkgpath).After(t1) {
				return false
			} else {
				fmt.Println("need update package:", pkg)
				return true
			}
		}
	} else {
		if recheckupcnt < 5 {
			recheckupcnt += 1
			time.Sleep(3 * time.Second)
			goto recheckup
		} else {
			var t2 time.Time
			//t2 :=
			//getdirgofiletime(pkgpath, &t2)
			wu.GetDirMaxModTimeExcl(pkgpath, pkgpath, &t2, regexp.MustCompile("^v[0-9]+$|.*[.]zip$|.*[.]tar.gz$|.*[.]exe$|^[a-zA-Z0-9_\\-]+$"))
			if t2.IsZero() {
				return true
			} else {
				pkgname := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
				pzr := regexp.MustCompile(".*/" + pkgname + "[^/\\\\]*[.]zip$")
				ret := false
				diallfi(pkgpath, func(pa s, isl bool, di fs.DirEntry) error {
					if pzr.MatchString(pa) {
						ret = true
						return e("found")
					}
					return nil
				})
				return ret
			}
		}
	}
	return false
}

func WalkDir(dir string, reservepkg, forcereget bool) {
	if !(dir[len(dir)-1] == '/' || dir[len(dir)-1] == '\\') {
		if strings.HasSuffix(wu.AppDir(), "/go/src/") {

		} else {
			fmt.Println("错误:运行目录应该在/go/src/目录")
		}
		return
	}
	dirinfo, err := ioutil.ReadDir(dir)
	if err == nil {
		for _, di := range dirinfo {
			if di.IsDir() {
				WalkDir(dir+di.Name(), reservepkg, forcereget)
			} else {
				if di.Name() == "go.mod" {
					ctt3, err2 := ioutil.ReadFile(dir + di.Name())
					ctt := string(ctt3)
					if err2 == nil {
						l1 := strings.Index(ctt, "require (")
						l2 := strings.LastIndex(ctt, ")")
						fmt.Println(l1, l2, string(ctt))
						var lns []string
						if l1 == -1 || l2 == -1 {
							lns2 := strings.Split(ctt, "\n")
							for k := 0; k < len(lns2); k++ {
								if strings.HasPrefix(lns2[k], "require") {
									lns = append(lns, lns2[k][7:])
								}
							}
						} else {
							ctt2 := ctt[l1+len("require (") : l2]
							lns = strings.Split(ctt2, "\n")
						}
						pgkdownload(lns, reservepkg, forcereget)
					}
				}
			}
		}
	}
}

func pgkdownload(lns []string, reservpkg, forcereget bool) {
	gopath, _ := os.LookupEnv("GOPATH")
	gopath += "/src/"
	lnsm := make(map[string]bool)
	for _, ln := range lns {
		ln = sr(ln, "\\", "/")
		lnstr := strings.Trim(ln, " \r\n\t/\\")
		lnstr = sr(lnstr, "\\", "/")
		if spref(lnstr, "https://") {
			lnstr = lnstr[si(lnstr, "//")+2:]
		}
		realpkgpath := ""
		if spref(lnstr, "github.com") {
			if cnt(lnstr, "/") >= 3 {
				lnstr = regexp.MustCompile("(.*?/.*?/.*?)/.*").FindStringSubmatch(lnstr)[1]
			}
		} else {
			if len(lnstr) > 0 && isa(lnstr[0]) {
				dpr("convert pkg", lnstr, strings.HasPrefix(lnstr, "github.com"), " to github")
				if strings.HasPrefix(lnstr, "github.com") == false {
					ctt := urlctt("https://pkg.go.dev/" + lnstr)
					dpr("query url", "https://pkg.go.dev/"+lnstr, "ctt", len(ctt))
					if len(ctt) < 512 {
						dpr("ctt:", s(ctt))
					}
					lis := rx("(?ism)<a href=\"([^>]*)\" title=\"([^>]*)\" target=\"_blank\" rel=\"noopener\">([^<]+)</a>").FindAllStringSubmatch(s(ctt), -1)
					dpr("regex match", len(lis), "lis", lis)
					fia(gopath+"/go_pkg_convert_to_github_address.txt", z(lnstr+"\n"))
					for _, li := range lis {
						li[3] = strs(li[3])
						if shp(li[3], "github.com") {
							realpkgpath = lnstr
							fia(gopath+"/go_pkg_convert_to_github_address.txt", z(lnstr+"\t"+li[1]+"\n"))
							lnstr = li[1]
							break
						} else {

						}
					}
				}
			}
			if realpkgpath == "" {
				continue
			} else {
				dpr("found pkg github", realpkgpath, "is", lnstr)
			}
		}
		i3 := strings.Index(lnstr, " ")
		if i3 != -1 && (unicode.IsUpper(rune(lnstr[0])) || unicode.IsLower(rune(lnstr[0]))) || i3 == -1 {
			pkgpath := ""
			if i3 == -1 {
				pkgpath = lnstr
			} else {
				pkgpath = lnstr[0:i3]
			}
			if si(pkgpath, "..") != -1 || si(pkgpath, "/") == -1 {
				dpr("error path", pkgpath)
				continue
			}
			if strings.HasPrefix(pkgpath, "github.com/") {
				vsuf := pkgpath[strings.LastIndex(pkgpath, "/"):]
				if (vsuf[0] == 'V' || vsuf[0] == 'v') && wu.IsNumber(vsuf[1:]) {
					pkgpath = pkgpath[:strings.LastIndex(pkgpath, "/")]
				}
				_, bold := lnsm[pkgpath]
				if bold {
					continue
				} else {
					lnsm[pkgpath] = true
				}
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				var bupdate bool = true
				if !(!wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0) {
					//bupdate = checkpkgneedupdate(ppath, pkgpath)
				}
				//P(forcereget)
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 || bupdate || forcereget {
					if die(gopath + pkgpath + "/vendor") {
						wpr("have vendor pkg need forceget:", gopath+pkgpath)
						continue
					}
					if bupdate || forcereget {
						logf.Write([]byte("update:" + ppath + "\n"))
						ppds, _ := os.ReadDir(ppath)
						for _, dd := range ppds {
							if dd.IsDir() {
								if regexp.MustCompile("^v[0-9]+$").MatchString(dd.Name()) {

								} else {
									os.RemoveAll(ppath + "/" + dd.Name())
								}
							} else {
								os.RemoveAll(ppath + "/" + dd.Name())
							}
						}
					} else {
						logf.Write([]byte("download:" + ppath + "\n"))
					}
					logf.Sync()
					wu.MakePathDirExists(ppath)
					pkgname := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
					//https://codeload.github.com/felixge/httpsnoop/zip/master
					downtrycnt := 0

				retryget:
					fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/master")
					_, _, httpcode, redi := wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/master", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
					dpr("redi:", redi, "httpcode:", httpcode)
					if httpcode != 200 {
						time.Sleep(D2s)
						fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/heads/main")
						_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
						dpr("redi:", redi, "httpcode:", httpcode)
						if httpcode != 200 {
							time.Sleep(D2s)
							fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/heads/master")
							_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/heads/master", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
							dpr("redi:", redi, "httpcode:", httpcode)
							if httpcode != 200 {
								time.Sleep(D2s)
								fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/master")
								_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/targz/tags/heads/master", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
								dpr("redi:", redi, "httpcode:", httpcode)
								if httpcode != 200 {
									time.Sleep(D2s)
									fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/main")
									_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
									dpr("redi:", redi, "httpcode:", httpcode)
								}
							}
						}
					}
					if httpcode == 200 {
						cmd := exec.Command("C:\\Program Files\\7-Zip\\7z.exe", "x", "-o"+gopath+pkgpath+"", ""+gopath+pkgpath+"\\"+pkgname+".zip")
						cmd.Stderr = cmd.Stdout
						opi, _ := cmd.StdoutPipe()
						haveerr := false
						cmd.Start()
						szrb := wu.BpGet(MB)
						defer wu.BpPut(szrb)
						for opi != nil && true {
							n, e := opi.Read(szrb)
							if e != nil {
								//P(e)
								break
							}
							if si(s(szrb[:n]), "Errors") != -1 {
								haveerr = true
							}
							dpr(s(szrb[:n]))
						}
						cmd.Wait()
						if haveerr == true {
							downtrycnt += 1
							if downtrycnt <= 3 {
								time.Sleep(3 * time.Second)
								goto retryget
							}
						}

						time.Sleep(1 * time.Second)
						crrt := fir(gopath + pkgpath + "/" + "error.go")
						if haveerr || si(s(crrt), "package error") != -1 {
							if regexp.MustCompile("github[.]com[/\\\\][a-zA-Z\\-0-9]+/").MatchString(gopath + pkgpath + "/") {
								wu.RemoveDirAll(gopath + pkgpath + "/")
							}
						} else {
							tartest := false
						recheckdir:
							if die(gopath + pkgpath + "/" + pkgname + "-master") {
								wu.MoveDir(gopath+pkgpath+"/"+pkgname+"-master", gopath+pkgpath)
							} else if die(gopath + pkgpath + "/" + pkgname + "-main") {
								wu.MoveDir(gopath+pkgpath+"/"+pkgname+"-main", gopath+pkgpath)
							} else {
								bdomv := false
								dirs := wu.GetDirSubDirName(gopath+pkgpath, ".*")
								for _, dina := range dirs {
									if strings.HasSuffix(dina, "-master") {
										wu.MoveDir(gopath+pkgpath+"/"+dina, gopath+pkgpath)
										bdomv = true
										break
									} else if strings.HasSuffix(dina, "-main") {
										wu.MoveDir(gopath+pkgpath+"/"+dina, gopath+pkgpath)
										bdomv = true
										break
									}
								}
								if bdomv == false {
									//tar文件
									if tartest == false && fie(""+gopath+pkgpath+"\\"+pkgname) {
										cmd := exec.Command("C:\\Program Files\\7-Zip\\7z.exe", "x", "-o"+gopath+pkgpath+"", ""+gopath+pkgpath+"\\"+pkgname)
										cmd.Stderr = cmd.Stdout
										opi, _ := cmd.StdoutPipe()
										haveerr := false
										cmd.Start()
										szrb := wu.BpGet(MB)
										defer wu.BpPut(szrb)
										for opi != nil && true {
											n, e := opi.Read(szrb)
											if e != nil {
												//P(e)
												break
											}
											if si(s(szrb[:n]), "Errors") != -1 {
												haveerr = true
											}
											dpr(s(szrb[:n]))
										}
										cmd.Wait()
										if haveerr == true {
											downtrycnt += 1
											if downtrycnt <= 3 {
												time.Sleep(3 * time.Second)
												goto retryget
											}
										} else {
											goto recheckdir
										}
										os.Remove(gopath + pkgpath + "\\" + pkgname)
									}
									E("不能找到解压出的目录", gopath+pkgpath+"/"+pkgname+"-master", "or", gopath+pkgpath+"/"+pkgname+"-main")
								}
							}
							if !wu.FileExists(gopath + pkgpath + "/" + pkgname + ".zip") {
								fmt.Println("file didn't exists:", gopath+pkgpath+"/"+pkgname+".zip")
							} else {
								// finfo, finfe := os.Stat(goroot + pkgpath)
								// if finfe == nil {
								// 	dirinfo = append(dirinfo, finfo)
								// }
							}
							if reservpkg == false {
								os.Remove(gopath + pkgpath + "/" + pkgname + ".zip")
							} else {
								npa := gopath + pkgpath + "/" + pkgname + nowfnt() + ".zip"
								pad := wu.GetPathParent(npa)
								pad = wu.GetPathParent(pad)
								pan := wu.GetPathFileName(npa)
								os.Rename(gopath+pkgpath+"/"+pkgname+".zip", pad+pan)
							}
						}
						if realpkgpath != "" && si(realpkgpath, "..") == -1 {
							tpa := paa(gopath + realpkgpath)
							spa := paa(gopath + pkgpath)
							if tpa != spa {
								os.MkdirAll(padi(tpa), 0666)
								dpr("make link", "source", spa, "target", paa(gopath+realpkgpath))
								os.RemoveAll(tpa)
								if pae(spa) {
									if runtime.GOOS != "windows" {
										cmd := exec.Command("ln", "-s", spa, tpa)
										cmd.Run()
										ot, _ := cmd.Output()
										dpr(s(ot))
									} else {
										if fie(realpkgpath) {
											cmd := exec.Command("cmd", "/c", "mklink", tpa, spa)
											cmd.Run()
											ot, _ := cmd.Output()
											dpr(s(ot))
										} else {
											cmd := exec.Command("cmd", "/c", "mklink", "/D", tpa, spa)
											cmd.Run()
											ot, _ := cmd.Output()
											dpr(s(ot))
										}
										//wu.MakeWindowsLnk(realpkgpath, pkgpath)
									}
								} else {
									dpr("source not exist path", spa)
								}
							}
						}
					} else {
						if regexp.MustCompile("github[.]com[/\\\\][a-zA-Z\\-0-9]+/").MatchString(gopath+pkgpath+"/") && si(gopath+pkgpath+"/", "..") == -1 {
							wu.RemoveDirAll(gopath + pkgpath + "/")
						}
						downtrycnt += 1
						if downtrycnt >= 1 && (httpcode == 404 || httpcode == 400) {
							dpr("skip not exists pkg:", pkgpath)
						} else {
							//_, _, httpcode, _ := wu.UrlGetToFile("https://github.com/", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
							if fie(gopath+strr(pkgpath, "/\\")+".skip") == false && downtrycnt < 100 {
								time.Sleep(15 * time.Second)
								goto retryget
							} else {
								dpr("skip downtrycnt>=100 pkg:", pkgpath)
							}
						}
					}
				}
			} else {
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 {
					logf.Write([]byte("lose:" + ppath + "\n"))
					logf.Sync()
				}
			}
		}
	}
}

func pgkdown(lns []string) {
	gopath, _ := os.LookupEnv("GOPATH")
	gopath += "/src/"
	for _, ln := range lns {
		ln = sr(ln, "\\", "/")
		lnstr := strings.Trim(ln, " \r\n\t/\\")
		lnstr = sr(lnstr, "\\", "/")
		if spref(lnstr, "https://") {
			lnstr = lnstr[si(lnstr, "//")+2:]
		}
		realpkgpath := ""
		if spref(lnstr, "github.com") {
			if cnt(lnstr, "/") >= 3 {
				lnstr = regexp.MustCompile("(.*?/.*?/.*?)/.*").FindStringSubmatch(lnstr)[1]
			}
		} else {
			if len(lnstr) > 0 && isa(lnstr[0]) {
				dpr("convert pkg", lnstr, " to github")
				if strings.HasPrefix(lnstr, "github.com") == false {
					ctt := urlctt("https://pkg.go.dev/" + lnstr)
					dpr("query url", "https://pkg.go.dev/"+lnstr, "ctt", len(ctt))
					lis := rx("(?ism)<a href=\"([^>]*)\" title=\"([^>]*)\" target=\"_blank\" rel=\"noopener\">([^<]+)</a>").FindAllStringSubmatch(s(ctt), -1)
					dpr("regex match", len(lis))
					fia(gopath+"/go_pkg_convert_to_github_address.txt", z(lnstr+"\n"))
					for _, li := range lis {
						li[3] = strs(li[3])
						if shp(li[3], "github.com") {
							realpkgpath = lnstr
							fia(gopath+"/go_pkg_convert_to_github_address.txt", z(lnstr+"\t"+li[1]+"\n"))
							lnstr = li[1]
							break
						} else {

						}
					}
				}
			}
			if realpkgpath == "" {
				continue
			} else {
				dpr("found pkg github", realpkgpath, "is", lnstr)
			}
		}
		i3 := strings.Index(lnstr, " ")
		if i3 != -1 && (unicode.IsUpper(rune(lnstr[0])) || unicode.IsLower(rune(lnstr[0]))) || i3 == -1 {
			pkgpath := ""
			if i3 == -1 {
				pkgpath = lnstr
			} else {
				pkgpath = lnstr[0:i3]
			}
			if si(pkgpath, "..") != -1 || si(pkgpath, "/") == -1 {
				dpr("error path", pkgpath)
				continue
			}
			if strings.HasPrefix(pkgpath, "github.com/") {
				vsuf := pkgpath[strings.LastIndex(pkgpath, "/"):]
				if (vsuf[0] == 'V' || vsuf[0] == 'v') && wu.IsNumber(vsuf[1:]) {
					pkgpath = pkgpath[:strings.LastIndex(pkgpath, "/")]
				}
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				var bupdate bool = true
				if !(!wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0) {
					//bupdate = checkpkgneedupdate(ppath, pkgpath)
				}
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 || bupdate {
					if die(gopath + pkgpath + "/vendor") {
						E("have vendor pkg need forceget:", gopath+pkgpath)
					}
					logf.Write([]byte("download:" + ppath + "\n"))
					logf.Sync()
					wu.MakePathDirExists(ppath)
					pkgname := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
					//https://codeload.github.com/felixge/httpsnoop/zip/master
					downtrycnt := 0

				retryget:
					fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/master")
					_, _, httpcode, redi := wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/master", nil, false, []string{"User-Agent", uagent}, nil, pkgname+"-"+nowfnt()+".zip", 30*time.Second, 10800*time.Second, "")
					dpr("redi:", redi, "httpcode:", httpcode)
					if httpcode != 200 {
						time.Sleep(D2s)
						fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/heads/main")
						_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, pkgname+"-"+nowfnt()+".zip", 30*time.Second, 10800*time.Second, "")
						dpr("redi:", redi, "httpcode:", httpcode)
						if httpcode != 200 {
							time.Sleep(D2s)
							fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/heads/master")
							_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/heads/master", nil, false, []string{"User-Agent", uagent}, nil, pkgname+"-"+nowfnt()+".zip", 30*time.Second, 10800*time.Second, "")
							dpr("redi:", redi, "httpcode:", httpcode)
							if httpcode != 200 {
								time.Sleep(D2s)
								fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/master")
								_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/targz/tags/heads/master", nil, false, []string{"User-Agent", uagent}, nil, pkgname+"-"+nowfnt()+".zip", 30*time.Second, 10800*time.Second, "")
								dpr("redi:", redi, "httpcode:", httpcode)
								if httpcode != 200 {
									time.Sleep(D2s)
									fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/main")
									_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, pkgname+"-"+nowfnt()+".zip", 30*time.Second, 10800*time.Second, "")
									dpr("redi:", redi, "httpcode:", httpcode)
									if httpcode != 200 {
										time.Sleep(D2s)
										fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/develop")
										_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/heads/develop", nil, false, []string{"User-Agent", uagent}, nil, pkgname+"-"+nowfnt()+".zip", 30*time.Second, 10800*time.Second, "")
										dpr("redi:", redi, "httpcode:", httpcode)
									}
								}
							}
						}
					}
					if httpcode == 200 {
						dpr("下载成功")
					} else if downtrycnt < 3 {
						downtrycnt += 1
						time.Sleep(15 * time.Second)
						goto retryget
					}
				}
			} else {
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 {
					logf.Write([]byte("lose:" + ppath + "\n"))
					logf.Sync()
				}
			}
		}
	}
}

func githubuvget(ur s) (r, ver s) {
	mas := regexp.MustCompile("(.*?/.*?/.*?)/(.*)").FindStringSubmatch(ur)
	r = mas[1]
	mas1 := regexp.MustCompile("(v[0-9]+)").FindStringSubmatch(ur)
	if len(mas1) > 0 && (mas1[1] == mas[2] || len(mas[2]) > len(mas1[1]) && mas[2][len(mas1[1])] == '/') {
		ver = mas1[1]
		return r, ver
	}
	return
}

func pgkdownloadlatest(lns []string, reservpkg, forcereget bool, findversion, vendorpath s, showver bool) {
	gopath, _ := os.LookupEnv("GOPATH")
	gopath += "/src/"
	lnsm := make(map[string]bool)
	for _, ln := range lns {
		ln = sr(ln, "\\", "/")
		lnstr := strings.Trim(ln, " \r\n\t/\\")
		if spref(lnstr, "https://") {
			lnstr = lnstr[si(lnstr, "//")+2:]
		}
		realpkgpath := ""
		//dpr("lni", lni, "lns", len(lns), cnt(lnstr, "/"), lnstr)
		if spref(lnstr, "github.com") {
			if cnt(lnstr, "/") >= 3 {
				lnstr, findversion = githubuvget(lnstr)
			}
		} else {
			if len(lnstr) > 0 && isa(lnstr[0]) {
				dpr("convert pkg", lnstr, " to github")
				if strings.HasPrefix(lnstr, "github.com") == false {
					ctt := urlctt("https://pkg.go.dev/" + lnstr)
					dpr("query url", "https://pkg.go.dev/"+lnstr, "ctt", len(ctt))
					lis := rx("(?ism)<a href=\"([^>]*)\" title=\"([^>]*)\" target=\"_blank\" rel=\"noopener\">([^<]+)</a>").FindAllStringSubmatch(s(ctt), -1)
					dpr("regex match", len(lis))
					fia(gopath+"/go_pkg_convert_to_github_address.txt", z(lnstr+"\n"))
					for _, li := range lis {
						li[3] = strs(li[3])
						if shp(li[3], "github.com") {
							realpkgpath = lnstr
							fia(gopath+"/go_pkg_convert_to_github_address.txt", z(lnstr+"\t"+li[1]+"\n"))
							lnstr = li[1]
							break
						} else {

						}
					}
				}
			}
			if realpkgpath == "" {
				continue
			} else {
				dpr("found pkg github", realpkgpath, "is", lnstr)
			}
		}
		i3 := strings.Index(lnstr, " ")
		if i3 != -1 && (unicode.IsUpper(rune(lnstr[0])) || unicode.IsLower(rune(lnstr[0]))) || i3 == -1 {
			pkgpath := ""
			if i3 == -1 {
				pkgpath = lnstr
			} else {
				pkgpath = lnstr[0:i3]
			}
			if si(pkgpath, "..") != -1 || si(pkgpath, "/") == -1 {
				//dpr("error path", pkgpath)
				continue
			}
			if strings.HasPrefix(pkgpath, "github.com/") {
				pkgsub := pkgpath[len("github.com/"):]
				vsuf := pkgpath[strings.LastIndex(pkgpath, "/"):]
				if (vsuf[0] == 'V' || vsuf[0] == 'v') && wu.IsNumber(vsuf[1:]) {
					pkgpath = pkgpath[:strings.LastIndex(pkgpath, "/")]
				}
				_, bold := lnsm[pkgpath]
				if bold == true {
					continue
				}
				lnsm[pkgpath] = true
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				var bupdate bool
				if findversion == "" && !(!wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0) {
					bupdate = checkpkgneedupdate(ppath, pkgpath)
				}
				//P("forcereget", forcereget)
				if findversion != "" || !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 || bupdate || forcereget || vendorpath != "" {
					if die(gopath + pkgpath + "/vendor") {
						dpr("(skip)have vendor pkg need forceget:", gopath+pkgpath)
						continue
					}
					if vendorpath != "" {
						ppath = vendorpath + "/" + pkgpath + "/"
					}

					if bupdate || forcereget {
						logf.Write([]byte("update:" + ppath + "\n"))
						ppds, _ := os.ReadDir(ppath)
						for _, dd := range ppds {
							if dd.IsDir() {
								if regexp.MustCompile("^v[0-9]+$").MatchString(dd.Name()) {

								} else {
									os.RemoveAll(ppath + "/" + dd.Name())
								}
							} else {
								os.RemoveAll(ppath + "/" + dd.Name())
							}
						}
					} else {
						logf.Write([]byte("download:" + ppath + "\n"))
					}
					logf.Sync()
					wu.MakePathDirExists(ppath)
					pkgname := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
					//https://codeload.github.com/felixge/httpsnoop/zip/master
					downtrycnt := 0
					ver := ""
				retryget:
					var httpcode int
					var ctt z
					savepath := gopath + pkgpath
					if vendorpath != "" {
						savepath = vendorpath + "/" + pkgpath + "/"
					}
					if cnt(findversion, ".") == 2 {
						ver = findversion
						if si(findversion, ".") != -1 {
							findversion = findversion[:si(findversion, ".")]
						}
						//refer:https://codeload.github.com/goplus/gop/tar.gz/refs/tags/v1.4.5
						fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/tags/" + ver)
						_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
						dpr("httpcode:", httpcode)
						if httpcode != 200 {
							time.Sleep(D2s)
							fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/tags/" + ver)
							_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
							dpr("httpcode:", httpcode)
							//E(0)
						}
					} else {
						ctt, _, _, httpcode, _ = wu.UrlGet("https://api.github.com/repos/"+pkgsub, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
						fmt.Println("api url httpcode", httpcode, "https://api.github.com/repos/"+pkgsub)
						if httpcode == 200 {
							//wu.WriteFile("aaa.txt", ctt)
							cttstr := string(ctt)
							l1 := strings.Index(cttstr, "\"tags_url\":\"")
							cttstr = cttstr[l1+len("\"tags_url\":\""):]
							tagurl := tri(cttstr[:strings.Index(cttstr, ",")], " \r\n\t'\"")

							ctt, _, _, httpcode, _ := wu.UrlGet(tagurl, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
							fmt.Println("tagurl httpcode", httpcode, tagurl)
							if httpcode == 200 {
								dpr("findversion", findversion, "vendorpath", vendorpath)
								//wu.WriteFile("aaa.txt", ctt)
								cttstr := string(ctt)
								//dpr(cttstr)
								vre := regexp.MustCompile("\"name\":\\s*\"([^\"]+)\"")
								vmas := vre.FindAllStringSubmatch(cttstr, -1)
								for i := 0; i < len(vmas); i += 1 {
									dpr(pkgsub, "version", vmas[i][1])
								}
								// l1 := strings.Index(cttstr, "\"name\":\"")
								// cttstr = cttstr[l1+len("\"name\":\""):]
								// ver = tri(cttstr[:strings.Index(cttstr, ",")], " \r\n\t'\"")
								if len(vmas) > 0 {
									ver = vmas[0][1]
								}
								if findversion != "" {
									for _, ve := range vmas {
										if spref(ve[1], findversion) {
											ver = ve[1]
											break
										}
									}
								}
								if si(findversion, ".") != -1 {
									findversion = findversion[:si(findversion, ".")]
								}
								if showver == false {
									findversion = ""
								}
								//refer:https://codeload.github.com/goplus/gop/tar.gz/refs/tags/v1.4.5
								fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/tags/" + ver)
								_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
								dpr("httpcode:", httpcode)
								if httpcode != 200 {
									time.Sleep(D2s)
									fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/tags/" + ver)
									_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
									dpr("httpcode:", httpcode)
									//E(0)
								}
							}
						}
					}
					var redi s
					if ver == "" || wu.FileExists(savepath+"/"+pkgname+ver+".zip") == false {
						fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/master")
						_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/master", nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
						dpr("redi:", redi, "httpcode:", httpcode)
						if httpcode != 200 {
							time.Sleep(D2s)
							fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/heads/main")
							_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
							dpr("redi:", redi, "httpcode:", httpcode)
							if httpcode != 200 {
								time.Sleep(D2s)
								fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/heads/master")
								_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/heads/master", nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
								dpr("redi:", redi, "httpcode:", httpcode)
								if httpcode != 200 {
									time.Sleep(D2s)
									fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/master")
									_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/targz/tags/heads/master", nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
									dpr("redi:", redi, "httpcode:", httpcode)
									if httpcode != 200 {
										time.Sleep(D2s)
										fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/heads/main")
										_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
										dpr("redi:", redi, "httpcode:", httpcode)
									}
								}
							}
						}

					}

					if httpcode == 200 {
						dpr("extract to", savepath+"/"+findversion+"/")
						cmd := exec.Command("C:\\Program Files\\7-Zip\\7z.exe", "x", "-o"+savepath+"/"+findversion+"/", ""+savepath+"\\"+findversion+"/"+finastd(pkgname+ver)+".zip")
						cmd.Stderr = cmd.Stdout
						opi, _ := cmd.StdoutPipe()
						haveerr := false
						cmd.Start()
						szrb := wu.BpGet(MB)
						defer wu.BpPut(szrb)
						for opi != nil && true {
							n, e := opi.Read(szrb)
							if e != nil {
								//P(e)
								break
							}
							if si(s(szrb[:n]), "Errors") != -1 {
								haveerr = true
							}
							dpr(s(szrb[:n]))
						}
						cmd.Wait()
						if haveerr == true {
							downtrycnt += 1
							if downtrycnt <= 3 {
								time.Sleep(3 * time.Second)
								goto retryget
							}
						}

						time.Sleep(1 * time.Second)

						crrt := fir(gopath + pkgpath + "/" + findversion + "/" + "error.go")
						if si(s(crrt), "package error") != -1 {
							if regexp.MustCompile("github[.]com[/\\\\][a-zA-Z\\-0-9]+/").MatchString(savepath+"/"+findversion+"/") &&
								si(savepath+"/"+findversion+"/", "..") == -1 {
								wu.RemoveDirAll(gopath + pkgpath + "/" + findversion + "/")
							}
						} else {
							dds, _ := os.ReadDir(gopath + pkgpath + "/" + findversion + "/")
							for _, dd := range dds {
								if dd.IsDir() && regexp.MustCompile("^v[0-9]+$").MatchString(dd.Name()) == false {
									dpr("move dir:", savepath+"/"+findversion+"/"+dd.Name(), savepath+"/"+findversion+"/")
									dpr("move dir result", wu.MoveDir(savepath+"/"+findversion+"/"+dd.Name(), savepath+"/"+findversion+"/"))
								}
							}
							if !wu.FileExists(gopath + pkgpath + "/" + findversion + "/" + finastd(pkgname+ver) + ".zip") {
								fmt.Println("file didn't exists:", savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip")
							} else {
								// finfo, finfe := os.Stat(goroot + pkgpath)
								// if finfe == nil {
								// 	dirinfo = append(dirinfo, finfo)
								// }
							}
							if reservpkg == false {
								os.Remove(gopath + pkgpath + "/" + findversion + "/" + finastd(pkgname+ver) + ".zip")
							} else {
								npa := gopath + pkgpath + "/" + findversion + "/" + finastd(pkgname+nowfnt()+ver) + ".zip"
								pad := wu.GetPathParent(npa)
								pad = wu.GetPathParent(pad)
								pan := wu.GetPathFileName(npa)
								os.Rename(savepath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", pad+pan)
							}
						}
						if realpkgpath != "" && si(realpkgpath, "..") == -1 {
							tpa := paa(gopath + realpkgpath)
							spa := paa(gopath + pkgpath)
							if tpa != spa {
								os.MkdirAll(padi(tpa), 0666)
								dpr("make link", "source", spa, "target", paa(gopath+realpkgpath))
								os.RemoveAll(tpa)
								if pae(spa) {
									if runtime.GOOS != "windows" {
										cmd := exec.Command("ln", "-s", spa, tpa)
										cmd.Run()
										ot, _ := cmd.Output()
										dpr(s(ot))
									} else {
										if fie(realpkgpath) {
											cmd := exec.Command("cmd", "/c", "mklink", tpa, spa)
											cmd.Run()
											ot, _ := cmd.Output()
											dpr(s(ot))
										} else {
											cmd := exec.Command("cmd", "/c", "mklink", "/D", tpa, spa)
											cmd.Run()
											ot, _ := cmd.Output()
											dpr(s(ot))
										}
										//wu.MakeWindowsLnk(realpkgpath, pkgpath)
									}
								} else {
									dpr("source not exist path", spa)
								}
							}
						}
					} else {
						if regexp.MustCompile("github[.]com[/\\\\][a-zA-Z\\-0-9]+/").MatchString(gopath + pkgpath + "/" + findversion + "/") {
							wu.RemoveDirAll(gopath + pkgpath + "/" + findversion + "/")
						}
						downtrycnt += 1
						if downtrycnt <= 3 {
							time.Sleep(15 * time.Second)
							goto retryget
						}
					}
				} else {
					dpr("it is newest or have modified skip")
				}
			} else {
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 {
					logf.Write([]byte("lose:" + ppath + "\n"))
					logf.Sync()
				}
			}
			findversion = ""
		}
	}
}

func pgklsv(lns []string, reservpkg, forcereget bool, findversion s) {
	gopath, _ := os.LookupEnv("GOPATH")
	gopath += "/src/"
	for _, ln := range lns {
		ln = sr(ln, "\\", "/")
		lnstr := strings.Trim(ln, " \r\n\t/\\")
		if spref(lnstr, "https://") {
			lnstr = lnstr[si(lnstr, "//")+2:]
		}

		dpr(cnt(lnstr, "/"), lnstr)
		if spref(lnstr, "github.com") {
			if cnt(lnstr, "/") >= 3 {
				lnstr, findversion = githubuvget(lnstr)
			}
		} else {
			continue
		}
		i3 := strings.Index(lnstr, " ")
		if i3 != -1 && (unicode.IsUpper(rune(lnstr[0])) || unicode.IsLower(rune(lnstr[0]))) || i3 == -1 {
			pkgpath := ""
			if i3 == -1 {
				pkgpath = lnstr
			} else {
				pkgpath = lnstr[0:i3]
			}
			if strings.HasPrefix(pkgpath, "github.com/") {
				pkgsub := pkgpath[len("github.com/"):]
				vsuf := pkgpath[strings.LastIndex(pkgpath, "/"):]
				if (vsuf[0] == 'V' || vsuf[0] == 'v') && wu.IsNumber(vsuf[1:]) {
					pkgpath = pkgpath[:strings.LastIndex(pkgpath, "/")]
				}
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				var bupdate bool
				if forcereget == false && (findversion == "" && !(!wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0)) {
					bupdate = checkpkgneedupdate(ppath, pkgpath)
				}
				//P("forcereget", forcereget)
				if findversion != "" || !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 || bupdate || forcereget {
					if die(gopath + pkgpath + "/vendor") {
						dpr("(skip)have vendor pkg need forceget:", gopath+pkgpath)
						continue
					}

					if bupdate || forcereget {
						logf.Write([]byte("update:" + ppath + "\n"))
						ppds, _ := os.ReadDir(ppath)
						for _, dd := range ppds {
							if dd.IsDir() {
								if regexp.MustCompile("^v[0-9]+$").MatchString(dd.Name()) {

								} else {
									os.RemoveAll(ppath + "/" + dd.Name())
								}
							} else {
								os.RemoveAll(ppath + "/" + dd.Name())
							}
						}
					} else {
						logf.Write([]byte("download:" + ppath + "\n"))
					}
					logf.Sync()
					wu.MakePathDirExists(ppath)
					pkgname := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
					//https://codeload.github.com/felixge/httpsnoop/zip/master
					ver := ""
					var httpcode int
					var ctt z
					if cnt(findversion, ".") == 2 {
						ver = findversion
						if si(findversion, ".") != -1 {
							findversion = findversion[:si(findversion, ".")]
						}
						//refer:https://codeload.github.com/goplus/gop/tar.gz/refs/tags/v1.4.5
						fmt.Println("download:" + "https://codeload." + pkgpath + "/zip/refs/tags/" + ver)
						_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+pkgpath+"/zip/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
						dpr("httpcode:", httpcode)
						if httpcode != 200 {
							time.Sleep(D2s)
							fmt.Println("download:" + "https://codeload." + pkgpath + "/tar.gz/refs/tags/" + ver)
							_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+pkgpath+"/tar.gz/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", 30*time.Second, 10800*time.Second, "")
							dpr("httpcode:", httpcode)
							//E(0)
						}
					} else {
						ctt, _, _, httpcode, _ = wu.UrlGet("https://api.github.com/repos/"+pkgsub, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
						fmt.Println("api url httpcode", httpcode, "https://api.github.com/repos/"+pkgsub)
						if httpcode == 200 {
							//wu.WriteFile("aaa.txt", ctt)
							cttstr := string(ctt)
							l1 := strings.Index(cttstr, "\"tags_url\":\"")
							cttstr = cttstr[l1+len("\"tags_url\":\""):]
							tagurl := tri(cttstr[:strings.Index(cttstr, ",")], " \r\n\t'\"")

							ctt, _, _, httpcode, _ := wu.UrlGet(tagurl, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
							fmt.Println("tagurl httpcode", httpcode, tagurl)
							if httpcode == 200 {
								//wu.WriteFile("aaa.txt", ctt)
								cttstr := string(ctt)
								//dpr(cttstr)
								vre := regexp.MustCompile("\"name\":\\s*\"([^\"]+)\"")
								vmas := vre.FindAllStringSubmatch(cttstr, -1)
								for i := 0; i < len(vmas); i += 1 {
									dpr(pkgsub, "version", vmas[i][1])
								}
							}
						}
					}
				}
			} else {
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 {
					logf.Write([]byte("lose:" + ppath + "\n"))
					logf.Sync()
				}
			}
			findversion = ""
		}
	}
}

func githubpkgunzip(pkgs []s) {
	gopath, _ := os.LookupEnv("GOPATH")
	gopath += "/src/"
	for _, ln := range pkgs {
		ln = sr(ln, "\\", "/")
		lnstr := strings.Trim(ln, " \r\n\t/\\")
		if spref(lnstr, "https://") {
			lnstr = lnstr[si(lnstr, "//")+2:]
		}

		dpr(cnt(lnstr, "/"), lnstr)
		var findversion s
		mas := regexp.MustCompile(("[/\\\\](v[0-9]+)[/\\\\]")).FindStringSubmatch(lnstr)
		if len(mas) > 0 {
			findversion = mas[1]
		}

		if spref(lnstr, "github.com") {
			if cnt(lnstr, "/") >= 3 {
				lnstr = othergituv(lnstr)
			}
		} else {
			continue
		}
		i3 := strings.Index(lnstr, " ")
		if i3 != -1 && (unicode.IsUpper(rune(lnstr[0])) || unicode.IsLower(rune(lnstr[0]))) || i3 == -1 {
			pkgpath := ""
			if i3 == -1 {
				pkgpath = lnstr
			} else {
				pkgpath = lnstr[0:i3]
			}
			if strings.HasPrefix(pkgpath, "github.com/") {
				//pkgsub := pkgpath[len("github.com/"):]
				pkgname := pkgpath[strings.LastIndex(pkgpath, "/")+1:]
				ver := ""
				reservpkg := false
				if fie("" + gopath + pkgpath + "\\" + findversion + "/" + finastd(pkgname+ver) + ".zip") {
					cmd := exec.Command("C:\\Program Files\\7-Zip\\7z.exe", "x", "-o"+gopath+pkgpath+"/"+findversion+"/", ""+gopath+pkgpath+"\\"+findversion+"/"+finastd(pkgname+ver)+".zip")
					cmd.Stderr = cmd.Stdout
					opi, _ := cmd.StdoutPipe()
					haveerr := false
					cmd.Start()
					szrb := wu.BpGet(MB)
					defer wu.BpPut(szrb)
					for opi != nil && true {
						n, e := opi.Read(szrb)
						if e != nil {
							//P(e)
							break
						}
						if si(s(szrb[:n]), "Errors") != -1 {
							haveerr = true
						}
						dpr(s(szrb[:n]))
					}
					cmd.Wait()
					time.Sleep(1 * time.Second)
					crrt := fir(gopath + pkgpath + "/" + findversion + "/" + "error.go")
					if haveerr == true || si(s(crrt), "package error") != -1 {
						if regexp.MustCompile("github[.]com[/\\\\][a-zA-Z\\-0-9]+/").MatchString(gopath+pkgpath+"/"+findversion+"/") && si(gopath+pkgpath+"/"+findversion+"/", "..") == -1 {
							wu.RemoveDirAll(gopath + pkgpath + "/" + findversion + "/")
						}
					} else {
						dds, dde := os.ReadDir(gopath + pkgpath + "/" + findversion + "/")
						dpr(dds, dde)
						for _, dd := range dds {
							if dd.IsDir() && regexp.MustCompile("^v[0-9]+$").MatchString(dd.Name()) == false {
								dpr("move dir:", gopath+pkgpath+"/"+findversion+"/"+dd.Name(), gopath+pkgpath+"/"+findversion+"/")
								dpr("move dir result", wu.MoveDir(gopath+pkgpath+"/"+findversion+"/"+dd.Name(), gopath+pkgpath+"/"+findversion+"/"))
							}
						}
						if !wu.FileExists(gopath + pkgpath + "/" + findversion + "/" + finastd(pkgname+ver) + ".zip") {
							fmt.Println("file didn't exists:", gopath+pkgpath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip")
						} else {
							// finfo, finfe := os.Stat(goroot + pkgpath)
							// if finfe == nil {
							// 	dirinfo = append(dirinfo, finfo)
							// }
						}
						if reservpkg == false {
							os.Remove(gopath + pkgpath + "/" + findversion + "/" + finastd(pkgname+ver) + ".zip")
						} else {
							npa := gopath + pkgpath + "/" + findversion + "/" + finastd(pkgname+nowfnt()+ver) + ".zip"
							pad := wu.GetPathParent(npa)
							pad = wu.GetPathParent(pad)
							pan := wu.GetPathFileName(npa)
							os.Rename(gopath+pkgpath+"/"+findversion+"/"+finastd(pkgname+ver)+".zip", pad+pan)
						}
					}
				}
			}
		}
	}
}

func pgkdownloadvendor(lns []string, reservpkg, forcereget bool, version string) {
	gopath, _ := os.LookupEnv("GOPATH")
	goroot, _ := os.LookupEnv("GOROOT")
	gopath += "/src/"
	for _, ln := range lns {
		ln = sr(ln, "\\", "/")
		lnstr := strings.Trim(ln, " \r\n\t/\\")
		if spref(lnstr, "https://") {
			lnstr = lnstr[si(lnstr, "//")+2:]
		}
		verpkgpa := ""
		if spref(lnstr, "github.com") && cnt(lnstr, "/") >= 3 {
			if regexp.MustCompile("(.*?/.*?/.*?)/v[0-9].*").MatchString(lnstr) {
				verpkgpa = lnstr
			}
			lnstr = regexp.MustCompile("(.*?/.*?/.*?)/.*").FindStringSubmatch(lnstr)[1]
		}
		i3 := strings.Index(lnstr, " ")
		if i3 != -1 && (unicode.IsUpper(rune(lnstr[0])) || unicode.IsLower(rune(lnstr[0]))) || i3 == -1 {
			pkgpath := ""
			if i3 == -1 {
				pkgpath = lnstr
			} else {
				pkgpath = lnstr[0:i3]
			}
			if strings.HasPrefix(pkgpath, "github.com/") {
				ckdirs := []s{pkgpath}
				exists := make(map[string][]byte, 0)
				notexists := make(map[string][]byte, 0)

				for i := 0; i < len(ckdirs); i++ {
					if ckdirs[i] == "." {
						ckdirs[i] = dicur()
					} else if si(ckdirs[i], "..") != -1 {
						ckdirs[i] = paa(ckdirs[i])
					}
					GoLibDirFindNeedDir(ckdirs[i], exists, notexists)
				}
				dpr("notexists", len(notexists))
				strls := []string{}
				for k, _ := range notexists {
					//LP("not exists", k, string(v))
					k = strs(k)
					if k != "" {
						strls = append(strls, string(k))
					}
				}
				dpr("need pkgs", strls)
				if len(strls) > 0 {
					for _, deppkg := range strls {
						if spref(deppkg, "github.com") && cnt(deppkg, "/") >= 3 {
							deppkg = regexp.MustCompile("(.*?/.*?/.*?)/.*").FindStringSubmatch(lnstr)[1]
						}
						if die(pkgpath + "/vender/" + deppkg) {
							continue
						}

						if die(gopath + deppkg) {
							if verpkgpa != "" {
								deppkg = verpkgpa
							}
							wu.BackupDirIgnore(gopath+deppkg, gopath+deppkg, pkgpath+"/vender/"+deppkg, "*.o\n*.obj\n*.lo\n*.pyc\n*.pyo\n# python动态链接库\n#*.pyd\n**/.git/\n*.exe\n*.pdb\n*.log\n*.pch\n**/*.tlog/\n*.idb\n*~\n*.ipch\n*.VC.db\n**/.vs/\n**/.qtc_clangd/\n*.ilk\n/archives/\n/backup/\n/netdisk/\n/go/src/github.com/runsys/mwdb/test/\n*.sdf\n/book/\n/mdx词典/\n*.apk\n*~\n#c动态链接库\n#*.dll\n*.test\n*.pack\n**temp/\n**cache/;")
						} else if die(goroot + "/src/" + deppkg) {

						} else {
							gmctt := fir(gopath + pkgpath + "/go.mod")
							gmls := ssp(s(gmctt), "\n")
							ver := ""
							for _, gl := range gmls {
								if gl == deppkg {
									gl = trs(gl[:sim(gl, "//")])
									gl2 := ssp(gl, " ")
									dpr(pkgpath, "vender", gl2)
									if len(gl2) != 2 {
										continue
									}
									vpkgpath := gl2[0]
									ver = gl2[1]
									if strings.HasPrefix(vpkgpath, "github.com/") == false {
										continue
									}
									vls := ssp(ver, "-")
									if len(vls) >= 2 {
										ver = ""
									}
									break
								}
							}
							vpkgpath := deppkg

							pkgsub := vpkgpath[len("github.com/"):]
							ppath := gopath + pkgpath + "/vendor/" + vpkgpath + "/"
							ppdirinfo, err4 := ioutil.ReadDir(ppath)
							var bupdate bool
							if !(!wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0) {
								bupdate = checkpkgneedupdate(ppath, vpkgpath)
							}
							//P("forcereget", forcereget)
							if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 || bupdate || forcereget {
								if bupdate || forcereget {
									logf.Write([]byte("update:" + ppath + "\n"))
									//wu.RemoveDirAll(ppath)
								} else {
									logf.Write([]byte("download:" + ppath + "\n"))
								}
								logf.Sync()
								wu.MakePathDirExists(ppath)
								pkgname := vpkgpath[strings.LastIndex(vpkgpath, "/")+1:]
								//https://codeload.github.com/felixge/httpsnoop/zip/master
								downtrycnt := 0
							retryget:
								//refer:https://codeload.github.com/goplus/gop/tar.gz/refs/tags/v1.4.5
								fmt.Println("download:" + "https://codeload." + vpkgpath + "/zip/refs/tags/" + ver)
								_, _, httpcode, _ := wu.UrlGetToFile("https://codeload."+vpkgpath+"/zip/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+ver+".zip", 30*time.Second, 10800*time.Second, "")
								dpr("httpcode:", httpcode)
								if httpcode != 200 {
									time.Sleep(D2s)
									fmt.Println("download:" + "https://codeload." + vpkgpath + "/tar.gz/refs/tags/" + ver)
									_, _, httpcode, _ = wu.UrlGetToFile("https://codeload."+vpkgpath+"/tar.gz/refs/tags/"+ver, nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+ver+".zip", 30*time.Second, 10800*time.Second, "")
									dpr("httpcode:", httpcode)
									//E(0)

									ctt, _, _, httpcode, _ := wu.UrlGet("https://api.github.com/repos/"+pkgsub, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
									fmt.Println("api url httpcode", httpcode, "https://api.github.com/repos/"+pkgsub)
									if httpcode == 200 {
										//wu.WriteFile("aaa.txt", ctt)
										cttstr := string(ctt)
										l1 := strings.Index(cttstr, "\"tags_url\":\"")
										cttstr = cttstr[l1+len("\"tags_url\":\""):]
										tagurl := tri(cttstr[:strings.Index(cttstr, ",")], " \r\n\t'\"")

										ctt, _, _, httpcode, _ := wu.UrlGet(tagurl, nil, false, nil, nil, 30*time.Second, 10800*time.Second, nil, "", "")
										fmt.Println("tagurl httpcode", httpcode, tagurl)
										if httpcode == 200 {
											//wu.WriteFile("aaa.txt", ctt)
											cttstr := string(ctt)
											//dpr(cttstr)
											vre := regexp.MustCompile("\"name\":\\s*\"([^\"]+)\"")
											vmas := vre.FindAllStringSubmatch(cttstr, -1)
											for i := 0; i < len(vmas); i += 1 {
												dpr(pkgsub, "version", vmas[i][1])
											}
										}
									}
								}

								if ver == "" || wu.FileExists(gopath+vpkgpath+"/"+pkgname+ver+".zip") == false {
									ver = ""
									fmt.Println("download:" + "https://codeload." + vpkgpath + "/zip/master")
									_, _, httpcode, redi := wu.UrlGetToFile("https://codeload."+vpkgpath+"/zip/master", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
									dpr("redi:", redi, "httpcode:", httpcode)
									if httpcode != 200 {
										time.Sleep(D2s)
										fmt.Println("download:" + "https://codeload." + vpkgpath + "/zip/refs/heads/main")
										_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+vpkgpath+"/zip/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
										dpr("redi:", redi, "httpcode:", httpcode)
										if httpcode != 200 {
											time.Sleep(D2s)
											fmt.Println("download:" + "https://codeload." + vpkgpath + "/zip/refs/heads/master")
											_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+vpkgpath+"/zip/refs/heads/master", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
											dpr("redi:", redi, "httpcode:", httpcode)
											if httpcode != 200 {
												time.Sleep(D2s)
												fmt.Println("download:" + "https://codeload." + vpkgpath + "/tar.gz/refs/heads/master")
												_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+vpkgpath+"/targz/tags/heads/master", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
												dpr("redi:", redi, "httpcode:", httpcode)
												if httpcode != 200 {
													time.Sleep(D2s)
													fmt.Println("download:" + "https://codeload." + vpkgpath + "/tar.gz/refs/heads/main")
													_, _, httpcode, redi = wu.UrlGetToFile("https://codeload."+vpkgpath+"/tar.gz/refs/heads/main", nil, false, []string{"User-Agent", uagent}, nil, gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+".zip", 30*time.Second, 10800*time.Second, "")
													dpr("redi:", redi, "httpcode:", httpcode)
												}
											}
										}
									}

								}

								if httpcode == 200 {
									cmd := exec.Command("C:\\Program Files\\7-Zip\\7z.exe", "x", "-o"+gopath+pkgpath+"/vendor/"+vpkgpath+"/"+"", ""+gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+ver+".zip")
									cmd.Stderr = cmd.Stdout
									opi, _ := cmd.StdoutPipe()
									haveerr := false
									cmd.Start()
									szrb := wu.BpGet(MB)
									defer wu.BpPut(szrb)
									for opi != nil && true {
										n, e := opi.Read(szrb)
										if e != nil {
											//P(e)
											break
										}
										if si(s(szrb[:n]), "Errors") != -1 {
											haveerr = true
										}
										dpr(s(szrb[:n]))
									}
									cmd.Wait()
									if haveerr == true {
										downtrycnt += 1
										if downtrycnt <= 3 {
											time.Sleep(3 * time.Second)
											goto retryget
										}
									}

									time.Sleep(1 * time.Second)
									dds, dde := os.ReadDir(gopath + pkgpath + "/vendor/" + vpkgpath + "/")
									dpr(dds, dde)
									for _, dd := range dds {
										if dd.IsDir() {
											dpr("move dir:", gopath+pkgpath+"/vendor/"+vpkgpath+"/"+dd.Name(), gopath+pkgpath+"/vendor/"+vpkgpath+"/")
											dpr("move dir result", wu.MoveDir(gopath+pkgpath+"/vendor/"+vpkgpath+"/"+dd.Name(), gopath+pkgpath+"/vendor/"+vpkgpath+"/"))
										}
									}
									if !wu.FileExists(gopath + vpkgpath + "/" + pkgname + ver + ".zip") {
										fmt.Println("file didn't exists:", gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+ver+".zip")
									} else {
										// finfo, finfe := os.Stat(goroot + vpkgpath)
										// if finfe == nil {
										// 	dirinfo = append(dirinfo, finfo)
										// }
									}
									if reservpkg == false {
										os.Remove(gopath + pkgpath + "/vendor/" + vpkgpath + "/" + pkgname + ver + ".zip")
									} else {
										npa := gopath + pkgpath + "/vendor/" + vpkgpath + "/" + pkgname + nowfnt() + ver + ".zip"
										pad := wu.GetPathParent(npa)
										pad = wu.GetPathParent(pad)
										pan := wu.GetPathFileName(npa)
										os.Rename(gopath+pkgpath+"/vendor/"+vpkgpath+"/"+pkgname+ver+".zip", pad+pan)
									}
								} else {
									time.Sleep(15 * time.Second)
									goto retryget
								}
							}
						}
					}
				}
			} else {
				ppath := gopath + pkgpath + "/"
				ppdirinfo, err4 := ioutil.ReadDir(ppath)
				if !wu.DirExists(ppath) || err4 == nil && len(ppdirinfo) == 0 {
					logf.Write([]byte("lose:" + ppath + "\n"))
					logf.Sync()
				}
			}
		}
	}
}

func FixDirPkg(dir string, existsDirMap, notexistsDirMap map[string][]byte) (dirs []string) {
	goroot, _ := os.LookupEnv("GOROOT")
	var dirgofiles []string
	wu.GetDirAllFile(dir, regexp.MustCompile(".*[.]go$"), &dirgofiles)
	log.Println("dir", dir, "dirgofiles", dir)
	for i := 0; i < len(dirgofiles); i++ {
		ctt, _ := ioutil.ReadFile(dirgofiles[i])
		maes := regexp.MustCompile("import\\s+\"(.*?)\"").FindStringSubmatch(string(ctt))
		if len(maes) >= 2 {
			mastr := strings.Trim(maes[1], " \r\n\ta-zA-Z0-9")
			if !(wu.DirExists(mastr) || wu.DirExists(goroot+`\src\`+mastr)) {
				//log.Println("n", maes[1])
				notexistsDirMap[mastr] = []byte(dirgofiles[i] + "\n" + maes[1])
			} else {
				existsDirMap[mastr] = []byte(dirgofiles[i] + "\n" + maes[1])
			}
		}
		maes = regexp.MustCompile("(?ism)import\\s+[(](.*?)[)]").FindStringSubmatch(string(ctt))
		if len(maes) >= 2 {
			malis := regexp.MustCompile("[\r\n]+").Split(maes[1], -1)
			gg := []byte(dirgofiles[i] + "\n" + maes[1])
			for j := 0; j < len(malis); j++ {
				malis[j] = strings.Trim(malis[j], "\" \r\n\t")
				if strings.Index(malis[j], " ") != -1 {
					endstr := malis[j][strings.Index(malis[j], " "):]
					malis[j] = malis[j][:strings.Index(malis[j], " ")]
					if strings.Index(endstr, " ") != -1 {
						if !(wu.DirExists(malis[j]) || wu.DirExists(goroot+`\src\`+malis[j])) {
							malis[j] = endstr[:strings.Index(endstr, " ")]
							malis[j] = strings.Trim(malis[j], " \r\n\t")
						}
					}
				}
				if strings.HasPrefix(malis[j], "//") {
					continue
				}
				if !(wu.DirExists(malis[j]) || wu.DirExists(goroot+`\src\`+malis[j])) {
					//log.Println("n", maes[1])
					notexistsDirMap[malis[j]] = gg
				} else {
					existsDirMap[malis[j]] = gg
				}
			}
		}
	}
	dir2 := dir + "/go.mod"
	ctt2, _ := ioutil.ReadFile(dir2)
	maes := regexp.MustCompile("require\\s+([^\r\n\t]+)").FindStringSubmatch(string(ctt2))
	if len(maes) >= 2 {
		mastr := strings.Trim(maes[1], " \r\n\ta-zA-Z0-9")
		if !(wu.DirExists(mastr) || wu.DirExists(goroot+`\src\`+mastr)) {
			//log.Println("找到没有的库]", maes[1])
			notexistsDirMap[mastr] = []byte(dir + "/go.mod\n" + maes[1])
		} else {
			existsDirMap[mastr] = []byte(dir + "/go.mod\n" + maes[1])
		}
	}
	maes = regexp.MustCompile("(?ism)require\\s+[(](.*?)[)]").FindStringSubmatch(string(ctt2))
	if len(maes) >= 2 {
		malis := regexp.MustCompile("[\r\n]+").Split(maes[1], -1)
		gg := []byte(dir + "/go.mod\n" + maes[1])
		for j := 0; j < len(malis); j++ {
			malis[j] = strings.Trim(malis[j], " \r\n\t")
			if strings.Index(malis[j], " ") != -1 {
				endstr := malis[j][strings.Index(malis[j], " "):]
				malis[j] = malis[j][:strings.Index(malis[j], " ")]
				if strings.Index(endstr, " ") != -1 {
					if !(wu.DirExists(malis[j]) || wu.DirExists(goroot+`\src\`+malis[j])) {
						malis[j] = endstr[:strings.Index(endstr, " ")]
						malis[j] = strings.Trim(malis[j], " \r\n\t")
					}
				}
			}
			if strings.HasPrefix(malis[j], "//") {
				continue
			}
			if !(wu.DirExists(malis[j]) || wu.DirExists(goroot+`\src\`+malis[j])) {
				//log.Println("找到没有的库]", maes[1])
				notexistsDirMap[malis[j]] = gg
			} else {
				existsDirMap[malis[j]] = gg
			}
		}
	}
	return dirs
}

func githubuv(ur s) (rver s) {
	mas := regexp.MustCompile("(.*?/.*?/.*?)/(.*)").FindStringSubmatch(ur)
	r := mas[1]
	mas1 := regexp.MustCompile("(v[0-9]+)").FindStringSubmatch(ur)
	if len(mas1) > 0 && (mas1[1] == mas[2] || len(mas[2]) > len(mas1[1]) && mas[2][len(mas1[1])] == '/') {
		ver := mas1[1]
		return r + "/" + ver
	}
	return r
}

func othergituv(ur s) (r s) {
	mas := regexp.MustCompile("(.*?/.*?/.*?)/(.*)").FindStringSubmatch(ur)
	r = mas[1]
	return r
}

func GoLibDirFindNeedDir(dir string, existsDirMap, notexistsDirMap map[string][]byte) (dirs []string) {
	var dirgofiles []string
	gopath, _ := os.LookupEnv("GOPATH")
	goroot, _ := os.LookupEnv("GOROOT")
	gopath += "/src/"
	if dir[1] == ':' {
		wu.GetDirAllFile(dir, regexp.MustCompile(".*[.]go$"), &dirgofiles)
	} else {
		wu.GetDirAllFile(gopath+dir, regexp.MustCompile(".*[.]go$"), &dirgofiles)
	}
	//lp("dir", gopath+"/"+dir, "go files count", len(dirgofiles))
	startm := time.Now()
	for i := 0; i < len(dirgofiles); i++ {
		ctt, _ := ioutil.ReadFile(dirgofiles[i])
		if si(s(ctt), "func ") != -1 {
			ctt = ctt[:si(s(ctt), "func ")]
		}
		maes := regexp.MustCompile("import\\s+\"(.*?)\"").FindStringSubmatch(string(ctt))
		if len(maes) >= 2 {
			mastr := strings.Trim(maes[1], " \r\n\t")
			if spref(mastr, "github.com") && cnt(mastr, "/") >= 3 {
				mastr = githubuv(mastr)
			} else if cnt(mastr, "/") >= 3 {
				mastr = othergituv(mastr)
			}
			if !(wu.DirExists(gopath+mastr) || wu.DirExists(goroot+`\src\`+mastr)) {
				if time.Now().Unix()-startm.Unix() >= 3 {
					dpr("check gopath i", i, "total", len(dirgofiles), gopath+mastr, goroot+`\src\`+mastr, dirgofiles[i])
				}
				notexistsDirMap[mastr] = []byte(dirgofiles[i] + "\n" + maes[1])
			} else {
				existsDirMap[mastr] = []byte(dirgofiles[i] + "\n" + maes[1])
			}
		}
		maes = regexp.MustCompile("(?ism)import\\s+[(](.*?)[)]").FindStringSubmatch(string(ctt))
		if len(maes) >= 2 {
			malis := regexp.MustCompile("[\r\n]+").Split(maes[1], -1)
			gg := []byte(dirgofiles[i] + "\n" + maes[1])
			for j := 0; j < len(malis); j++ {
				malis[j] = strings.Trim(malis[j], " \r\n\t")
				malis[j] = strings.Trim(malis[j], "_abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ")
				malis[j] = strings.Trim(malis[j], " \r\n\t")
				malis[j] = strings.Trim(malis[j], "\"`")
				if strings.Index(malis[j], " ") != -1 {
					endstr := malis[j][strings.Index(malis[j], " "):]
					malis[j] = malis[j][:strings.Index(malis[j], " ")]
					if strings.Index(endstr, " ") != -1 {
						if !(wu.DirExists(gopath+malis[j]) || wu.DirExists(goroot+`\src\`+malis[j])) {
							malis[j] = endstr[:strings.Index(endstr, " ")]
							malis[j] = strings.Trim(malis[j], " \r\n\t")
						}
					}
				}
				if strings.HasPrefix(malis[j], "//") {
					continue
				}
				mastr := malis[j]
				if spref(mastr, "github.com") && cnt(mastr, "/") >= 3 {
					mastr = githubuv(mastr)
				} else if cnt(mastr, "/") >= 3 {
					mastr = othergituv(mastr)
				}
				if !(wu.DirExists(gopath+mastr) || wu.DirExists(goroot+`\src\`+mastr)) {
					if time.Now().Unix()-startm.Unix() >= 3 {
						dpr("check gopath j", j, "total", len(malis), "i", i, "total", len(dirgofiles), gopath+mastr, goroot+`\src\`+mastr, dirgofiles[i])
						startm = time.Now()
					}
					notexistsDirMap[mastr] = gg
				} else {
					existsDirMap[mastr] = gg
				}
			}
		}
	}
	dir2 := dir + "/go.mod"
	ctt2, _ := ioutil.ReadFile(dir2)
	maes := regexp.MustCompile("require\\s+([^\r\n\t]+)").FindStringSubmatch(string(ctt2))
	if len(maes) >= 2 {
		mastr := strings.Trim(maes[1], " \r\n\ta-zA-Z0-9")
		if spref(mastr, "github.com") && cnt(mastr, "/") >= 3 {
			mastr = githubuv(mastr)
		} else if cnt(mastr, "/") >= 3 {
			mastr = othergituv(mastr)
		}
		if !(wu.DirExists(gopath+mastr) || wu.DirExists(goroot+`\src\`+mastr)) {
			dpr("check gopath", gopath+mastr, goroot+`\src\`+mastr)
			notexistsDirMap[mastr] = []byte(dir + "/go.mod\n" + maes[1])
		} else {
			existsDirMap[mastr] = []byte(dir + "/go.mod\n" + maes[1])
		}
	}
	maes = regexp.MustCompile("(?ism)require\\s+[(](.*?)[)]").FindStringSubmatch(string(ctt2))
	if len(maes) >= 2 {
		malis := regexp.MustCompile("[\r\n]+").Split(maes[1], -1)
		gg := []byte(dir + "/go.mod\n" + maes[1])
		for j := 0; j < len(malis); j++ {
			malis[j] = strings.Trim(malis[j], " \r\n\t")
			if strings.Index(malis[j], " ") != -1 {
				endstr := malis[j][strings.Index(malis[j], " "):]
				malis[j] = malis[j][:strings.Index(malis[j], " ")]
				if strings.Index(endstr, " ") != -1 {
					if !(wu.DirExists(gopath+malis[j]) || wu.DirExists(goroot+`\src\`+malis[j])) {
						dpr("check gopath", gopath+malis[j], goroot+`\src\`+malis[j])
						malis[j] = endstr[:strings.Index(endstr, " ")]
						malis[j] = strings.Trim(malis[j], " \r\n\t")
					}
				}
			}
			if strings.HasPrefix(malis[j], "//") {
				continue
			}
			mastr := malis[j]
			if spref(mastr, "github.com") && cnt(mastr, "/") >= 3 {
				mastr = githubuv(mastr)
			} else if cnt(mastr, "/") >= 3 {
				mastr = othergituv(mastr)
			}
			if !(wu.DirExists(gopath+mastr) || wu.DirExists(goroot+`\src\`+mastr)) {
				dpr("check gopath:", gopath+mastr, goroot+`\src\`+mastr)
				notexistsDirMap[mastr] = gg
			} else {
				existsDirMap[mastr] = gg
			}
		}
	}
	return dirs
}

func LinZip(excludes []*regexp.Regexp, includes []*regexp.Regexp, zw *zip.Writer, RootDir, Dir string, bshowfile bool, reserveSizeMax, reserveSizeMin int64, reserveDateMax, reserveDateMin int64, zippath, apppath string, ignoresizeexts []string) {
	if !(strings.HasSuffix(Dir, "/") || strings.HasSuffix(Dir, "\\")) {
		if Dir == "." || Dir == "./" {
			Dir = wu.CurDir()
		}
		Dir = wu.StdDir(Dir + "/")
	}
	if !(strings.HasSuffix(RootDir, "/") || strings.HasSuffix(RootDir, "\\")) {
		if RootDir == "." || RootDir == "./" {
			RootDir = wu.CurDir()
		}
		RootDir = wu.StdDir(RootDir + "/")
	}
	dirs, dirse := os.ReadDir(Dir)
	if dirse == nil {
		for _, dir := range dirs {
			if dir.IsDir() {
				bexcludepass := true
				for _, re1 := range excludes {
					if re1.MatchString(Dir + dir.Name()) {
						bexcludepass = false
						break
					}
				}
				if bexcludepass {
					if bshowfile {
						log.Println("+:", Dir+dir.Name()+"/")
					}
					LinZip(excludes, includes, zw, RootDir, Dir+dir.Name(), bshowfile, reserveSizeMax, reserveSizeMin, reserveDateMax, reserveDateMin, zippath, apppath, ignoresizeexts)
				} else {
					if bshowfile {
						log.Println("-:", Dir+dir.Name()+"/")
					}
				}
			} else {
				if Dir+dir.Name() == zippath { //}|| Dir+dir.Name() == apppath {
					log.Println("-:", Dir+dir.Name())
					continue
				}
				bexcludepass := true
				for _, re1 := range excludes {
					if re1.MatchString(Dir + dir.Name()) {
						bexcludepass = false
						break
					}
				}
				bincludepass := true
				if len(includes) > 0 {
					bincludepass = false
					for _, re1 := range includes {
						if re1.MatchString(Dir + dir.Name()) {
							bincludepass = true
							break
						}
					}
				}
				bignoresize := false
				for si := 0; si < len(ignoresizeexts); si++ {
					if strings.HasSuffix(dir.Name(), "."+ignoresizeexts[si]) {
						bignoresize = true
					}
				}
				fileinfo, fileinfoe := dir.Info()
				if fileinfoe == nil && (bignoresize || reserveSizeMax == -1 && reserveSizeMin == -1 || reserveSizeMax != -1 && fileinfo.Size() < reserveSizeMax || reserveSizeMin != -1 && fileinfo.Size() > reserveSizeMin) && (reserveDateMax == -1 && reserveDateMin == -1 || reserveDateMax != -1 && fileinfo.ModTime().Unix() < reserveDateMax || reserveDateMin != -1 && fileinfo.ModTime().Unix() > reserveDateMin) {
					if bincludepass && bexcludepass {
						tempfilepath := wu.StdFilePath(Dir + dir.Name())
						zwf, zwfe := zw.Create(tempfilepath[len(RootDir):])
						if zwfe == nil {
							if bshowfile {
								log.Println("+:", tempfilepath)
							}
							ff, ffe := os.OpenFile(tempfilepath, os.O_RDONLY, 0666)
							if ffe == nil {
								io.Copy(zwf, ff)
								ff.Close()
							} else {
								log.Println("添加到zip文件失败:", Dir+dir.Name(), ffe.Error())
							}
						} else {
							log.Println("zw.Create错误", zwfe.Error(), tempfilepath)
						}
					} else {
						if bshowfile {
							log.Println("-:", Dir+dir.Name())
						}
					}
				} else {
					if fileinfoe != nil {
						log.Println("获取文件信息失败:", Dir+dir.Name(), fileinfoe.Error())
					} else if bshowfile {
						log.Println("-:", Dir+dir.Name())
					}
				}
			}
		}
	}
}

// fix no exist go packages
func fixdownload(pkgpaths []s, reservepkg, forcereget bool) {
	gopath, _ := os.LookupEnv("GOPATH")
	gopath += "/src/"
	goroot, _ := os.LookupEnv("GOROOT")
	goroot += "/src/"
	ckdirs := pkgpaths
	testedpkgs := make(map[string]bool)
recheck:
	exists := make(map[string][]byte, 0)
	notexists := make(map[string][]byte, 0)
	for i := 0; i < len(ckdirs); i++ {
		if ckdirs[i] == "." {
			ckdirs[i] = dicur()
		} else if si(ckdirs[i], "..") != -1 {
			ckdirs[i] = paa(ckdirs[i])
		}
		GoLibDirFindNeedDir(ckdirs[i], exists, notexists)
	}
	//dpr("go package not exists", len(notexists), notexists)
	strls := []string{}
	for k, _ := range notexists {
		k2 := strs(string(k))
		dpr("not exists", k2)
		if k2 != "" && si(k, ".") != -1 {
			_, b := testedpkgs[k2]
			if b == false {
				testedpkgs[k2] = true
				strls = append(strls, k2)
			}
		}
	}
	//LP("need pkgs", strls)
	if len(strls) > 0 {
		for _, pu := range strls {
			if cnt(pu, "/") <= 2 {
				pgkdownload([]s{pu}, reservepkg, forcereget)
			} else {
				ur := pu[:si(pu, "/")]
				ver := pu[si(pu, "/")+1:]
				pgkdownloadlatest([]s{ur}, reservepkg, forcereget, ver, "", true)
			}
		}
		for k, v := range notexists {
			exists[k] = v
		}
		//dpr("recheck")
		goto recheck
	}
	for k, _ := range exists {
		if sia(k, "/\\") != -1 && die(gopath+k) {
			fs := []string{}
			//fs1 := []string{}
			//P(k, len(k))
			wu.GetDirOneFile(gopath+k, regexp.MustCompile(".*[.]go$"), &fs)
			//wu.GetDirAllFile(goroot+k, regexp.MustCompile(".*[.]go$"), &fs1)
			if len(fs) == 0 { //&& len(fs1) == 0 {
				dpr("空包错误:"+k, "查找路径", gopath+k, goroot+k)
			}
		} else {
			dpr("无效或者空路径", gopath+k)
		}
	}
	return
}

// list out package no or exists package
func fixls(pkgpaths []s, reservepkg, forcereget bool) {
	ckdirs := pkgpaths
	exists := make(map[string][]byte, 0)
	notexists := make(map[string][]byte, 0)
	for i := 0; i < len(ckdirs); i++ {
		if ckdirs[i] == "." {
			ckdirs[i] = dicur()
		} else if si(ckdirs[i], "..") != -1 {
			ckdirs[i] = paa(ckdirs[i])
		}
		GoLibDirFindNeedDir(ckdirs[i], exists, notexists)
	}
	// dpr("already exist go packages:\n")
	// for k, _ := range exists {
	// 	dpr(k)
	// }
	notexists2 := []s{}
	for k, _ := range notexists {
		//LP("not exists", k, string(v))
		if k != "" && si(k, ".") != -1 {
			notexists2 = append(notexists2, string(k))
		}
	}
	dpr("\nnot exist go packages:", len(notexists2))
	for _, k := range notexists2 {
		dpr(string(k))
	}
}
