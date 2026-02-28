package main

import (
	"fmt"
	"io/fs"
	"os"
)

func distat() {
	//distat  dir_path
	dir_path := distd(os.Args[2])

	// xinas := []s{"D:/c盘统计/20251111T154921_3.log", "D:/c盘统计/wu_distat20251111T184327.log", "D:/c盘统计/wu_distat20251111T184611.log", "D:/c盘统计/wu_distat20251111T185303.log", "D:/c盘统计/wu_distat20251111T185850.log", "D:/c盘统计/wu_distat20251111T190236.log", "D:/c盘统计/新建文件夹/20251111T154921_2.log", "D:/c盘统计/20251111T154921_2.log"}
	// xisis := []d{423465170, 1005, 1200, 1973, 2219, 0, 0, 423446621}
	// xitis := []d{1762858551, 1762857807, 1762857971, 1762858383, 1762858730, 1762858956, 1762857780, 1762858251}
	// xinas := []s{"[D:/c盘统计/", "D:/c盘统计/新建文件夹/"}
	// xisis := []d{846928345, 0}
	// xitis := []d{1762858251, 1762857795}
	// var xipt s
	// var xisit d
	// var xitit d
	// sorm[int64](dcmp, func(i int) {
	// 	xipt = xinas[i]
	// 	xisit = xisis[i]
	// 	xitit = xitis[i]
	// },
	// 	func(l, r int) {
	// 		xinas[l] = xinas[r]
	// 		xisis[l] = xisis[r]
	// 		xitis[l] = xitis[r]
	// 	},
	// 	func(i int) {
	// 		xinas[i] = xipt
	// 		xisis[i] = xisit
	// 		xitis[i] = xitit
	// 	}, xisis, 0, len(xisis)-1)
	// fmt.Println(xinas)
	// fmt.Println(xisis)
	// fmt.Println(xitis)
	// return

	var outpath s
	if len(os.Args) >= 4 {
		outpath = os.Args[3]
	}
	var ff *os.File
	var ffe error
	if outpath != "" {
		ff, ffe = os.OpenFile(outpath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	}
	if ff == nil {
		ff, ffe = os.OpenFile(dir_path+"/wu_distat"+nowfilename()+".log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		if ffe != nil {
			ff, ffe = os.OpenFile("wu_distat"+nowfilename()+".log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		}
	}
	if ffe == nil {
		size := d0
		type siti struct {
			si d
			ti d
		}
		disizm := make(map[string]*siti)
		fisizm := make(map[string]*siti)
		var statfsize func(rt, di s)
		statfsize = func(rt, dipa s) {
			dis, _ := os.ReadDir(dipa)
			if len(dis) > 0 {
				for _, di := range dis {
					fi, infoe := di.Info()
					if infoe == nil {
						if di.IsDir() {
							pa := distd(dipa + "/" + di.Name())
							_, odb := disizm[pa]
							if odb == false {
								disizm[pa] = &siti{0, fi.ModTime().Unix()}
							}
							statfsize(rt, dipa+"/"+di.Name())
						} else {
							fisizm[fistd(dipa+"/"+di.Name())] = &siti{fi.Size(), fi.ModTime().Unix()}
							pls := ssp(dipa, "/")
							prepa := ""
							for i := len(pls) - 1; i >= 0; i -= 1 {
								if pls[i] == "" {
									continue
								}
								pa := distd(sjoin(pls[:i+1], "/"))
								if len(pa) < len(rt) {
									//pr(pa, rt)
									break
								}
								if prepa != pa {
									od, odb := disizm[pa]
									if odb {
										od.si += fi.Size()
										if dipa == sjoin(pls[:i+1], "/") && fi.ModTime().Unix() > od.ti {
											od.ti = fi.ModTime().Unix()
										}
									} else {
										disizm[pa] = &siti{fi.Size(), fi.ModTime().Unix()}
									}
									prepa = pa
								}
							}
							size += fi.Size()
						}
					}
				}
			}
		}
		statfsize(dir_path, dir_path)
		ff.Write(z("总大小:" + ds(size) + "\n"))

		ff.Write(z("wudistat按照文件大小排序:\n"))
		finas := []s{}
		fisis := []d{}
		fitis := []d{}
		for k, v := range fisizm {
			finas = append(finas, k)
			fisis = append(fisis, v.si)
			fitis = append(fitis, v.ti)
		}
		// fmt.Println(finas)
		// fmt.Println(fisis)
		// fmt.Println(fitis)

		var fipt s
		var fisit d
		var fitit d
		sorm[int64](dcmp, func(i int) {
			fipt = finas[i]
			fisit = fisis[i]
			fitit = fitis[i]
		},
			func(l, r int) {
				finas[l] = finas[r]
				fisis[l] = fisis[r]
				fitis[l] = fitis[r]
			},
			func(i int) {
				finas[i] = fipt
				fisis[i] = fisit
				fitis[i] = fitit
			}, fisis, 0, len(fisis)-1)
		// fmt.Println(finas)
		// fmt.Println(fisis)
		// fmt.Println(fitis)
		for i := len(finas) - 1; i >= 0; i -= 1 {
			pa := finas[i]
			si := fisis[i]
			ti := fitis[i]
			ff.Write(z(pa + "\t" + ds(si) + "\t" + sectms(ti) + "\n"))
		}

		ff.Write(z("wudistat按照文件日期排序:\n"))
		sorm[int64](dcmp, func(i int) {
			fipt = finas[i]
			fisit = fisis[i]
			fitit = fitis[i]
		},
			func(l, r int) {
				finas[l] = finas[r]
				fisis[l] = fisis[r]
				fitis[l] = fitis[r]
			},
			func(i int) {
				finas[i] = fipt
				fisis[i] = fisit
				fitis[i] = fitit
			}, fitis, 0, len(fitis)-1)
		for i := len(finas) - 1; i >= 0; i -= 1 {
			pa := finas[i]
			si := fisis[i]
			ti := fitis[i]
			ff.Write(z(pa + "\t" + ds(si) + "\t" + sectms(ti) + "\n"))
		}

		ff.Write(z("wudistat按照文件名称排序:\n"))
		sorm[string](scmp, func(i int) {
			fipt = finas[i]
			fisit = fisis[i]
			fitit = fitis[i]
		},
			func(l, r int) {
				finas[l] = finas[r]
				fisis[l] = fisis[r]
				fitis[l] = fitis[r]
			},
			func(i int) {
				finas[i] = fipt
				fisis[i] = fisit
				fitis[i] = fitit
			}, finas, 0, len(finas)-1)
		for i := 0; i < len(finas); i += 1 {
			pa := finas[i]
			si := fisis[i]
			ti := fitis[i]
			ff.Write(z(pa + "\t" + ds(si) + "\t" + sectms(ti) + "\n"))
		}

		ff.Write(z("wudistat按照目录大小排序:\n"))
		names := []s{}
		tis := []d{}
		sis := []d{}
		for k, v := range disizm {
			names = append(names, k)
			tis = append(tis, v.ti)
			sis = append(sis, v.si)
		}
		// fmt.Println(names)
		// fmt.Println(sis)
		// fmt.Println(tis)
		var pat s
		var sit d
		var tit d
		sorm[int64](dcmp, func(i int) {
			pat = names[i]
			sit = sis[i]
			tit = tis[i]
		},
			func(l, r int) {
				names[l] = names[r]
				sis[l] = sis[r]
				tis[l] = tis[r]
			},
			func(i int) {
				names[i] = pat
				sis[i] = sit
				tis[i] = tit
			}, sis, 0, len(sis)-1)
		// fmt.Println(names)
		// fmt.Println(sis)
		// fmt.Println(tis)
		for i := len(names) - 1; i >= 0; i -= 1 {
			pa := names[i]
			si := sis[i]
			ti := tis[i]
			ff.Write(z(pa + "\t" + ds(si) + "\t" + sectms(ti) + "\n"))
		}

		ff.Write(z("wudistat按照目录日期排序:\n"))
		sorm[int64](dcmp, func(i int) {
			pat = names[i]
			sit = sis[i]
			tit = tis[i]
		},
			func(l, r int) {
				names[l] = names[r]
				sis[l] = sis[r]
				tis[l] = tis[r]
			},
			func(i int) {
				names[i] = pat
				sis[i] = sit
				tis[i] = tit
			}, tis, 0, len(tis)-1)
		for i := len(names) - 1; i >= 0; i -= 1 {
			pa := names[i]
			si := sis[i]
			ti := tis[i]
			ff.Write(z(pa + "\t" + ds(si) + "\t" + sectms(ti) + "\n"))
		}

		ff.Write(z("wudistat按照目录名称排序:\n"))
		sorm[string](scmp, func(i int) {
			pat = names[i]
			sit = sis[i]
			tit = tis[i]
		},
			func(l, r int) {
				names[l] = names[r]
				sis[l] = sis[r]
				tis[l] = tis[r]
			},
			func(i int) {
				names[i] = pat
				sis[i] = sit
				tis[i] = tit
			}, names, 0, len(names)-1)
		for i, na := range names {
			ff.Write(z(na + "\t" + ds(sis[i]) + "\t" + sectms(tis[i]) + "\n"))
		}
	} else {
		ppr(ffe)
	}
}

func disizecmd() {
	//disize dir_path
	dir_path := distd(os.Args[2])
	totalsize := d0
	diall(dir_path, func(path s, isdir, islink bool, info fs.DirEntry) int {
		if isdir==false {
			totalsize += fisize(path)
		}
		return 0
	})
	fmt.Println("所有文件总大小:", husize(totalsize))
	return
}

func digitsize() {
	//digitsize dir_path
	dir_path := distd(os.Args[2])
	totalsize := d0
	diall(dir_path, func(path s, isdir, islink bool, info fs.DirEntry) int {
		if isdir {
			if ssuf(path, "/.git/") {
				totalsize += disize(path)
			}
		}
		return 0
	})
	fmt.Println("所有 .git 目录总大小:", husize(totalsize))
	return
}
