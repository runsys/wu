package main

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"os"
	"regexp"

	"github.com/runsys/wu"
)

func PathsSha1(paths []s) {
	var files []string
	for i := 0; i < len(paths); i += 1 {
		if wu.FileExists(paths[i]) {
			files = append(files, wu.ToAbsolutePath(paths[i]))
		} else {
			var dirfs []string
			wu.GetDirAllFile(paths[i], regexp.MustCompile(".*"), &dirfs)
			files = append(files, dirfs...)
		}
	}
	for i := 0; i < len(files); i += 1 {
		// ctt, ctte := ioutil.ReadFile(paths[i])
		// if ctte == nil {
		// 	mdtstr := wu.MD5Hash(string(ctt))
		// 	fmt.Println(paths[i], mdtstr)
		// }
		m5 := sha1.New()

		ff, ffe := os.OpenFile(files[i], os.O_RDONLY, 0666)
		if ffe == nil {
			ffsize, ffsizee := ff.Seek(0, os.SEEK_END)
			if ffsizee == nil {
				ff.Seek(0, os.SEEK_SET)
				buf := wu.BpGet(8 * 1024 * 1024)
				for i := int64(0); i < ffsize; i += 8 * 1024 * 1024 {
					rdn, rde := ff.Read(buf)
					if rdn != 0 {
						m5.Write(buf[:rdn])
					}
					if rde != nil {
						if rde.Error() != "EOF" {
							fmt.Println("file read error:", rde, "file", files[i])
						}
						break
					}
				}
				wu.BpPut(buf)
			} else {
				fmt.Println("Get file size error.")
			}
			ff.Close()
		} else {
			fmt.Println("Open file error")
		}

		m5bs := m5.Sum(nil)
		m5hex := wu.BytesToHex(m5bs)
		fmt.Printf("%s\t%s\r\n", files[i], m5hex)
	}
}

func PathsSha256(paths []s) {
	var files []string
	for i := 0; i < len(paths); i += 1 {
		if wu.FileExists(paths[i]) {
			files = append(files, wu.ToAbsolutePath(paths[i]))
		} else {
			var dirfs []string
			wu.GetDirAllFile(paths[i], regexp.MustCompile(".*"), &dirfs)
			files = append(files, dirfs...)
		}
	}
	for i := 0; i < len(files); i += 1 {
		// ctt, ctte := ioutil.ReadFile(paths[i])
		// if ctte == nil {
		// 	mdtstr := wu.MD5Hash(string(ctt))
		// 	fmt.Println(paths[i], mdtstr)
		// }
		m5 := sha256.New()

		ff, ffe := os.OpenFile(files[i], os.O_RDONLY, 0666)
		if ffe == nil {
			ffsize, ffsizee := ff.Seek(0, os.SEEK_END)
			if ffsizee == nil {
				ff.Seek(0, os.SEEK_SET)
				buf := wu.BpGet(8 * 1024 * 1024)
				for i := int64(0); i < ffsize; i += 8 * 1024 * 1024 {
					rdn, rde := ff.Read(buf)
					if rdn != 0 {
						m5.Write(buf[:rdn])
					}
					if rde != nil {
						if rde.Error() != "EOF" {
							fmt.Println("file read error:", rde, "file", files[i])
						}
						break
					}
				}
				wu.BpPut(buf)
			} else {
				fmt.Println("Get file size error.")
			}
			ff.Close()
		} else {
			fmt.Println("Open file error")
		}

		m5bs := m5.Sum(nil)
		m5hex := wu.BytesToHex(m5bs)
		fmt.Printf("%s\t%s\r\n", files[i], m5hex)
	}
}

func PathsSha512(paths []s) {
	var files []string
	for i := 0; i < len(paths); i += 1 {
		if wu.FileExists(paths[i]) {
			files = append(files, wu.ToAbsolutePath(paths[i]))
		} else {
			var dirfs []string
			wu.GetDirAllFile(paths[i], regexp.MustCompile(".*"), &dirfs)
			files = append(files, dirfs...)
		}
	}
	for i := 0; i < len(files); i += 1 {
		// ctt, ctte := ioutil.ReadFile(paths[i])
		// if ctte == nil {
		// 	mdtstr := wu.MD5Hash(string(ctt))
		// 	fmt.Println(paths[i], mdtstr)
		// }
		m5 := sha512.New()

		ff, ffe := os.OpenFile(files[i], os.O_RDONLY, 0666)
		if ffe == nil {
			ffsize, ffsizee := ff.Seek(0, os.SEEK_END)
			if ffsizee == nil {
				ff.Seek(0, os.SEEK_SET)
				buf := wu.BpGet(8 * 1024 * 1024)
				for i := int64(0); i < ffsize; i += 8 * 1024 * 1024 {
					rdn, rde := ff.Read(buf)
					if rdn != 0 {
						m5.Write(buf[:rdn])
					}
					if rde != nil {
						if rde.Error() != "EOF" {
							fmt.Println("file read error:", rde, "file", files[i])
						}
						break
					}
				}
				wu.BpPut(buf)
			} else {
				fmt.Println("Get file size error.")
			}
			ff.Close()
		} else {
			fmt.Println("Open file error")
		}

		m5bs := m5.Sum(nil)
		m5hex := wu.BytesToHex(m5bs)
		fmt.Printf("%s\t%s\r\n", files[i], m5hex)
	}
}

func PathsMd5(paths []s) {
	var files []string
	for i := 0; i < len(paths); i += 1 {
		if wu.FileExists(paths[i]) {
			files = append(files, wu.ToAbsolutePath(paths[i]))
		} else {
			var dirfs []string
			wu.GetDirAllFile(paths[i], regexp.MustCompile(".*"), &dirfs)
			files = append(files, dirfs...)
		}
	}
	for i := 0; i < len(files); i += 1 {
		// ctt, ctte := ioutil.ReadFile(paths[i])
		// if ctte == nil {
		// 	mdtstr := wu.MD5Hash(string(ctt))
		// 	fmt.Println(paths[i], mdtstr)
		// }
		m5 := md5.New()

		ff, ffe := os.OpenFile(files[i], os.O_RDONLY, 0666)
		if ffe == nil {
			ffsize, ffsizee := ff.Seek(0, os.SEEK_END)
			if ffsizee == nil {
				ff.Seek(0, os.SEEK_SET)
				buf := wu.BpGet(8 * 1024 * 1024)
				for i := int64(0); i < ffsize; i += 8 * 1024 * 1024 {
					rdn, rde := ff.Read(buf)
					if rdn != 0 {
						m5.Write(buf[:rdn])
					}
					if rde != nil {
						if rde.Error() != "EOF" {
							fmt.Println("file read error:", rde, "file", files[i])
						}
						break
					}
				}
				wu.BpPut(buf)
			} else {
				fmt.Println("Get file size error.")
			}
			ff.Close()
		} else {
			fmt.Println("Open file error")
		}

		m5bs := m5.Sum(nil)
		m5hex := wu.BytesToHex(m5bs)
		fmt.Printf("%s\t%s\r\n", files[i], m5hex)
	}
}
