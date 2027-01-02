package main

import (
	"fmt"
	"os"
)

// files read one line;
func frdl() {
	//frdl line_number file...
	var ind int
	var findstr string
	if isd(os.Args[2][0]) {
		ind = sI(os.Args[2])
	} else {
		ind = -1
		findstr = os.Args[2]
	}
	rl := U1{}
	rowsep := ""
	rowind := ""
	rowstart := ""
	rowed := ""
	for _, fi := range os.Args[3:] {
		if spre(fi, "rowsep=") {
			rowsep = fi[len("rowsep="):]
		} else if spre(fi, "rowind=") {
			rowind = fi[len("rowind="):]
		} else if spre(fi, "rowstart=") {
			rowstart = fi[len("rowstart="):]
		} else if spre(fi, "rowed=") {
			rowed = fi[len("rowed="):]
		}
	}
	for _, fi := range os.Args[3:] {
		ctt := fir(fi)
		if len(ctt) > 0 {
			lis := ssp(s(ctt), "\n")
			if findstr != "" {
				for lii, li := range lis {
					if si(li, findstr) != -1 {
						linum := lii + 1
						rl = append(rl, U1(Is(linum)+"\t"+fi+"\n")...)
						break
					}
				}
			}
			if ind >= 0 && ind < len(lis) {
				rl = append(rl, U1(lis[ind]+"\t"+fi+"\n")...)
			}
			if fie(strs(lis[len(lis)/2])) || rowsep != "" {
				for _, li := range lis {
					if rowsep != "" {
						lics := ssp(li, rowsep)
						if rowind != "" {
							if sI(rowind) < len(lics) {
								col := strs(lics[sI(rowind)])
								ctt := fir(col)
								if len(ctt) > 0 {
									lis2 := ssp(s(ctt), "\n")
									if findstr != "" {
										for lii, li := range lis2 {
											if si(li, findstr) != -1 {
												linum := lii + 1
												rl = append(rl, U1(Is(linum)+"\t"+col+"\n")...)
												break
											}
										}
									}
									if ind >= 0 && ind < len(lis2) {
										//fmt.Println(strs(lis2[ind]), col)
										rl = append(rl, U1(strs(lis2[ind])+"\t"+col+"\n")...)
									}
								}
							}
						} else if rowstart != "" {
							if sI(rowstart) < len(lics) {
								col := strs(sjoin(lics[sI(rowstart):], rowsep))
								ctt := fir(col)
								if len(ctt) > 0 {
									lis2 := ssp(s(ctt), "\n")
									if findstr != "" {
										for lii, li := range lis2 {
											if si(li, findstr) != -1 {
												linum := lii + 1
												rl = append(rl, U1(Is(linum)+"\t"+col+"\n")...)
												break
											}
										}
									}
									if ind >= 0 && ind < len(lis2) {
										//fmt.Println(strs(lis2[ind]), col)
										rl = append(rl, U1(strs(lis2[ind])+"\t"+col+"\n")...)
									}
								}
							}
						} else if rowed != "" {
							if sI(rowed) < len(lics) {
								col := strs(sjoin(lics[:sI(rowed)], rowsep))
								ctt := fir(col)
								if len(ctt) > 0 {
									lis2 := ssp(s(ctt), "\n")
									if findstr != "" {
										for lii, li := range lis2 {
											if si(li, findstr) != -1 {
												linum := lii + 1
												rl = append(rl, U1(Is(linum)+"\t"+col+"\n")...)
												break
											}
										}
									}
									if ind >= 0 && ind < len(lis2) {
										//fmt.Println(strs(lis2[ind]), col)
										rl = append(rl, U1(strs(lis2[ind])+"\t"+li+"\n")...)
									}
								}
							}
						}
					} else {
						li = strs(li)
						ctt := fir(li)
						if len(ctt) > 0 {
							lis := ssp(s(ctt), "\n")
							if findstr != "" {
								for lii, li := range lis {
									if si(li, findstr) != -1 {
										linum := lii + 1
										rl = append(rl, U1(Is(linum)+"\t"+li+"\n")...)
										break
									}
								}
							}
							if ind >= 0 && ind < len(lis) {
								rl = append(rl, U1(lis[ind]+"\t"+li+"\n")...)
							}
						}
					}
				}
			}
		}
	}
	fmt.Println(s(rl))
	return
}

// func ficmp() {
// 	//ficmp file1_path file2_path
// 	fi1 := distd(os.Args[2])
// 	fi2 := distd(os.Args[3])
// 	f1,f1e:=os.OpenFile(fi1,os.O_RDONLY,0666)
// 	if f1e!=nil {
// 		E(f1e)
// 	}
// 	f2,f2e:=os.OpenFile(fi2,os.O_RDONLY,0666)
// 	if f2e!=nil {
// 		E(f2e)
// 	}
// 	defer func(){
// 		f1.Close()
// 		f2.Close()
// 	}
// 	blocksize:=512

// }
