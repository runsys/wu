// walog by wangrlinrbo suirosu exgaya epowsal wlb iwlb@outlook.com exgaya@gmail.com from 20241230 all right reserved;
// 短名字就是为了输入快, 全部小写, 有缩写的用缩写, 不用下划线,直接连写全部小写
// range=rg, suffix=suf, prefix=pref, regex=rx, find=fd, match=ma, filepath=fi, dirpath=di, alpha=a, digit=i8, alphadigit=ad,split=sp,replace=rp,
// repeat=re,hex=h,target=tar,path=pa,link=lk, any=a,quote=q, many=m,pointer=poi,permutation=pm,combination=cb,quicksort=qs,quicksortmultiple=qsn,
// number=n|num,ceiling=ceil,byte=u1,bit=bi,rune=ru, bytes=U1, bits count=bin,bytes count=btn|bytes,integer and unsigned=iu, get=g, put=p,type=ty,
// nr=no recursive,
// 理想类型: i=int i1=int8 i2=int16 i4=int32 i8=int64 f8=float64 f4=float32 f8=float64 u8=uint u1=uint8 u2=uint16 u4=uint32 u8=uint64 s=string B=[]byte r=regex.Regexp rss=regex_string 取消d0d1常量有歧义为变量
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"log"
	"math"
	"math/big"
	"math/bits"
	"math/rand"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf16"
	"unsafe"

	"encoding/gob"

	//"github.com/go-vgo/robotgo"

	"github.com/golang/snappy"
	//"github.com/pierrec/lz4"
	"github.com/ulikunitz/xz"
	"gonum.org/v1/gonum/dsp/fourier"
)

type i1 = int8
type i2 = int16
type i4 = int32
type i8 = int64
type u1 = uint8
type u2 = uint16
type u4 = uint32
type u8 = uint64
type f4 = float32
type f8 = float64
type s = string
type b = bool
type I1 = []int8
type I2 = []int16
type I4 = []int32
type I8 = []int64
type U1 = []uint8
type U2 = []uint16
type U4 = []uint32
type U8 = []uint64
type F4 = []float32
type F8 = []float64
type S = []string
type B = []bool
type I = int     //仅用于外部类型转换
type U = uint    //仅用于外部类型转换
type Il = []int  //仅用于外部类型转换
type Ul = []uint //仅用于外部类型转换

var Imax = int(math.MaxInt)
var Imin = int(math.MinInt)
var Umax = uint(math.MaxUint)
var Umin = uint(0)
var i8max = i8(math.MaxInt64)
var i8min = i8(math.MinInt64)
var i4max = i4(math.MaxInt32)
var i4min = i4(math.MinInt32)
var i2max = i2(math.MaxInt16)
var i2min = i2(math.MinInt16)
var i1max = i1(math.MaxInt8)
var i1min = i1(math.MinInt8)
var u8max = ^uint64(0)
var u8min = uint64(0)
var u4max = ^uint32(0)
var u4min = uint32(0)
var u2max = ^uint16(0)
var u2min = uint16(0)
var u1max = ^uint8(0)
var u1min = uint8(0)
var f8max = math.MaxFloat64
var f8min = -math.MaxFloat64
var f4max = math.MaxFloat32
var f4min = -math.MaxFloat32
var timemax = time.Unix(math.MaxInt64/2, 0)

func li1(v any) (out i1) {
	return i1(reflect.ValueOf(v).Len())
}

func li2(v any) (out i2) {
	return i2(reflect.ValueOf(v).Len())
}

func li4(v any) (out i4) {
	return i4(reflect.ValueOf(v).Len())
}

func li8(v any) (out i8) {
	return i8(reflect.ValueOf(v).Len())
}

func lu1(v any) (out u1) {
	return u1(reflect.ValueOf(v).Len())
}

func lu2(v any) (out u2) {
	return u2(reflect.ValueOf(v).Len())
}

func lu4(v any) (out u4) {
	return u4(reflect.ValueOf(v).Len())
}

func lu8(v any) (out u8) {
	return u8(reflect.ValueOf(v).Len())
}

func lU(v any) (out U) {
	return U(reflect.ValueOf(v).Len())
}

func i1m(in i1) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func i2m(in i2) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func i4m(in i4) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func i8m(in i8) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func u1m(in u1) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func u2m(in u2) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func u4m(in u4) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func u8m(in u8) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func f4m(in f4) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func f8m(in f8) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func Im(in I) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func Um(in U) (out *byte) {
	return (*byte)(unsafe.Pointer(&in))
}
func i1i1(in i1) (out i1) {
	return i1(in)
}
func i1i2(in i1) (out i2) {
	return i2(in)
}
func i1i4(in i1) (out i4) {
	return i4(in)
}
func i1i8(in i1) (out i8) {
	return i8(in)
}
func i1u1(in i1) (out u1) {
	return u1(in)
}
func i1u2(in i1) (out u2) {
	return u2(in)
}
func i1u4(in i1) (out u4) {
	return u4(in)
}
func i1u8(in i1) (out u8) {
	return u8(in)
}
func i1f4(in i1) (out f4) {
	return f4(in)
}
func i1f8(in i1) (out f8) {
	return f8(in)
}
func i1I(in i1) (out I) {
	return I(in)
}
func i1U(in i1) (out U) {
	return U(in)
}
func i1s(in i1) (out s) {
	return s(in)
}
func i1b(in i1) (out b) {
	return in != 0
}
func i1I1(in i1) (out I1) {
	return I1{in}
}
func i1I2(in i1) (out I2) {
	return I2{i2(in)}
}
func i1I4(in i1) (out I4) {
	return I4{i4(in)}
}
func i1I8(in i1) (out I8) {
	return I8{i8(in)}
}
func i1U1(in i1) (out U1) {
	return U1{u1(in)}
}
func i1U2(in i1) (out U2) {
	return U2{u2(in)}
}
func i1U4(in i1) (out U4) {
	return U4{u4(in)}
}
func i1U8(in i1) (out U8) {
	return U8{u8(in)}
}
func i1F4(in i1) (out F4) {
	return F4{f4(in)}
}
func i1F8(in i1) (out F8) {
	return F8{f8(in)}
}
func i1Il(in i1) (out Il) {
	return Il{I(in)}
}
func i1Ul(in i1) (out Ul) {
	return Ul{U(in)}
}
func i1S(in i1) (out S) {
	return S{strconv.FormatInt(i8(in), 10)}
}
func i1B(in i1) (out B) {
	return B{in != 0}
}
func i1h(in i1) (out string) {
	return spf(2, '0', strconv.FormatInt(i8(in), 16))
}
func i1bit(in i1) (out string) {
	return fmt.Sprintf("%08b", in)
}
func i2i1(in i2) (out i1) {
	return i1(in)
}
func i2i2(in i2) (out i2) {
	return i2(in)
}
func i2i4(in i2) (out i4) {
	return i4(in)
}
func i2i8(in i2) (out i8) {
	return i8(in)
}
func i2u1(in i2) (out u1) {
	return u1(in)
}
func i2u2(in i2) (out u2) {
	return u2(in)
}
func i2u4(in i2) (out u4) {
	return u4(in)
}
func i2u8(in i2) (out u8) {
	return u8(in)
}
func i2f4(in i2) (out f4) {
	return f4(in)
}
func i2f8(in i2) (out f8) {
	return f8(in)
}
func i2I(in i2) (out I) {
	return I(in)
}
func i2U(in i2) (out U) {
	return U(in)
}
func i2s(in i2) (out s) {
	return s(in)
}
func i2b(in i2) (out b) {
	return in != 0
}
func i2I1(in i2) (out I1) {
	return I1{i1(in)}
}
func i2I2(in i2) (out I2) {
	return I2{i2(in)}
}
func i2I4(in i2) (out I4) {
	return I4{i4(in)}
}
func i2I8(in i2) (out I8) {
	return I8{i8(in)}
}
func i2U1(in i2) (out U1) {
	return U1{u1(in)}
}
func i2U2(in i2) (out U2) {
	return U2{u2(in)}
}
func i2U4(in i2) (out U4) {
	return U4{u4(in)}
}
func i2U8(in i2) (out U8) {
	return U8{u8(in)}
}
func i2F4(in i2) (out F4) {
	return F4{f4(in)}
}
func i2F8(in i2) (out F8) {
	return F8{f8(in)}
}
func i2Il(in i2) (out Il) {
	return Il{I(in)}
}
func i2Ul(in i2) (out Ul) {
	return Ul{U(in)}
}
func i2S(in i2) (out S) {
	return S{strconv.FormatInt(i8(in), 10)}
}
func i2B(in i2) (out B) {
	return B{in != 0}
}
func i2h(in i2) (out string) {
	return spf(4, '0', strconv.FormatInt(i8(in), 16))
}
func i2bit(in i2) (out string) {
	return fmt.Sprintf("%016b", in)
}
func i4i1(in i4) (out i1) {
	return i1(in)
}
func i4i2(in i4) (out i2) {
	return i2(in)
}
func i4i4(in i4) (out i4) {
	return i4(in)
}
func i4i8(in i4) (out i8) {
	return i8(in)
}
func i4u1(in i4) (out u1) {
	return u1(in)
}
func i4u2(in i4) (out u2) {
	return u2(in)
}
func i4u4(in i4) (out u4) {
	return u4(in)
}
func i4u8(in i4) (out u8) {
	return u8(in)
}
func i4f4(in i4) (out f4) {
	return f4(in)
}
func i4f8(in i4) (out f8) {
	return f8(in)
}
func i4I(in i4) (out I) {
	return I(in)
}
func i4U(in i4) (out U) {
	return U(in)
}
func i4s(in i4) (out s) {
	return s(in)
}
func i4b(in i4) (out b) {
	return in != 0
}
func i4I1(in i4) (out I1) {
	return I1{i1(in)}
}
func i4I2(in i4) (out I2) {
	return I2{i2(in)}
}
func i4I4(in i4) (out I4) {
	return I4{i4(in)}
}
func i4I8(in i4) (out I8) {
	return I8{i8(in)}
}
func i4U1(in i4) (out U1) {
	return U1{u1(in)}
}
func i4U2(in i4) (out U2) {
	return U2{u2(in)}
}
func i4U4(in i4) (out U4) {
	return U4{u4(in)}
}
func i4U8(in i4) (out U8) {
	return U8{u8(in)}
}
func i4F4(in i4) (out F4) {
	return F4{f4(in)}
}
func i4F8(in i4) (out F8) {
	return F8{f8(in)}
}
func i4Il(in i4) (out Il) {
	return Il{I(in)}
}
func i4Ul(in i4) (out Ul) {
	return Ul{U(in)}
}
func i4S(in i4) (out S) {
	return S{strconv.FormatInt(i8(in), 10)}
}
func i4B(in i4) (out B) {
	return B{in != 0}
}
func i4h(in i4) (out string) {
	return spf(8, '0', strconv.FormatInt(i8(in), 16))
}
func i4bit(in i4) (out string) {
	return fmt.Sprintf("%032b", in)
}
func i8i1(in i8) (out i1) {
	return i1(in)
}
func i8i2(in i8) (out i2) {
	return i2(in)
}
func i8i4(in i8) (out i4) {
	return i4(in)
}
func i8i8(in i8) (out i8) {
	return i8(in)
}
func i8u1(in i8) (out u1) {
	return u1(in)
}
func i8u2(in i8) (out u2) {
	return u2(in)
}
func i8u4(in i8) (out u4) {
	return u4(in)
}
func i8u8(in i8) (out u8) {
	return u8(in)
}
func i8f4(in i8) (out f4) {
	return f4(in)
}
func i8f8(in i8) (out f8) {
	return f8(in)
}
func i8I(in i8) (out I) {
	return I(in)
}
func i8U(in i8) (out U) {
	return U(in)
}
func i8s(in i8) (out s) {
	return strconv.FormatInt(i8(in), 10)
}
func i8b(in i8) (out b) {
	return in != 0
}
func i8I1(in i8) (out I1) {
	return I1{i1(in)}
}
func i8I2(in i8) (out I2) {
	return I2{i2(in)}
}
func i8I4(in i8) (out I4) {
	return I4{i4(in)}
}
func i8I8(in i8) (out I8) {
	return I8{i8(in)}
}
func i8U1(in i8) (out U1) {
	return U1{u1(in)}
}
func i8U2(in i8) (out U2) {
	return U2{u2(in)}
}
func i8U4(in i8) (out U4) {
	return U4{u4(in)}
}
func i8U8(in i8) (out U8) {
	return U8{u8(in)}
}
func i8F4(in i8) (out F4) {
	return F4{f4(in)}
}
func i8F8(in i8) (out F8) {
	return F8{f8(in)}
}
func i8Il(in i8) (out Il) {
	return Il{I(in)}
}
func i8Ul(in i8) (out Ul) {
	return Ul{U(in)}
}
func i8S(in i8) (out S) {
	return S{strconv.FormatInt(i8(in), 10)}
}
func i8B(in i8) (out B) {
	return B{in != 0}
}
func i8h(in i8) (out string) {
	return spf(16, '0', strconv.FormatInt(i8(in), 16))
}
func i8bit(in i8) (out string) {
	return fmt.Sprintf("%064b", in)
}
func u1i1(in u1) (out i1) {
	return i1(in)
}
func u1i2(in u1) (out i2) {
	return i2(in)
}
func u1i4(in u1) (out i4) {
	return i4(in)
}
func u1i8(in u1) (out i8) {
	return i8(in)
}
func u1u1(in u1) (out u1) {
	return u1(in)
}
func u1u2(in u1) (out u2) {
	return u2(in)
}
func u1u4(in u1) (out u4) {
	return u4(in)
}
func u1u8(in u1) (out u8) {
	return u8(in)
}
func u1f4(in u1) (out f4) {
	return f4(in)
}
func u1f8(in u1) (out f8) {
	return f8(in)
}
func u1I(in u1) (out I) {
	return I(in)
}
func u1U(in u1) (out U) {
	return U(in)
}
func u1s(in u1) (out s) {
	return s(in)
}
func u1b(in u1) (out b) {
	return in != 0
}
func u1I1(in u1) (out I1) {
	return I1{i1(in)}
}
func u1I2(in u1) (out I2) {
	return I2{i2(in)}
}
func u1I4(in u1) (out I4) {
	return I4{i4(in)}
}
func u1I8(in u1) (out I8) {
	return I8{i8(in)}
}
func u1U1(in u1) (out U1) {
	return U1{u1(in)}
}
func u1U2(in u1) (out U2) {
	return U2{u2(in)}
}
func u1U4(in u1) (out U4) {
	return U4{u4(in)}
}
func u1U8(in u1) (out U8) {
	return U8{u8(in)}
}
func u1F4(in u1) (out F4) {
	return F4{f4(in)}
}
func u1F8(in u1) (out F8) {
	return F8{f8(in)}
}
func u1Il(in u1) (out Il) {
	return Il{I(in)}
}
func u1Ul(in u1) (out Ul) {
	return Ul{U(in)}
}
func u1S(in u1) (out S) {
	return S{strconv.FormatUint(u8(in), 10)}
}
func u1B(in u1) (out B) {
	return B{in != 0}
}
func u1h(in u1) (out string) {
	return spf(2, '0', strconv.FormatUint(u8(in), 16))
}
func u1bit(in u1) (out string) {
	return fmt.Sprintf("%08b", in)
}
func u2i1(in u2) (out i1) {
	return i1(in)
}
func u2i2(in u2) (out i2) {
	return i2(in)
}
func u2i4(in u2) (out i4) {
	return i4(in)
}
func u2i8(in u2) (out i8) {
	return i8(in)
}
func u2u1(in u2) (out u1) {
	return u1(in)
}
func u2u2(in u2) (out u2) {
	return u2(in)
}
func u2u4(in u2) (out u4) {
	return u4(in)
}
func u2u8(in u2) (out u8) {
	return u8(in)
}
func u2f4(in u2) (out f4) {
	return f4(in)
}
func u2f8(in u2) (out f8) {
	return f8(in)
}
func u2I(in u2) (out I) {
	return I(in)
}
func u2U(in u2) (out U) {
	return U(in)
}
func u2s(in u2) (out s) {
	return strconv.FormatUint(u8(in), 10)
}
func u2b(in u2) (out b) {
	return in != 0
}
func u2I1(in u2) (out I1) {
	return I1{i1(in)}
}
func u2I2(in u2) (out I2) {
	return I2{i2(in)}
}
func u2I4(in u2) (out I4) {
	return I4{i4(in)}
}
func u2I8(in u2) (out I8) {
	return I8{i8(in)}
}
func u2U1(in u2) (out U1) {
	return U1{u1(in)}
}
func u2U2(in u2) (out U2) {
	return U2{u2(in)}
}
func u2U4(in u2) (out U4) {
	return U4{u4(in)}
}
func u2U8(in u2) (out U8) {
	return U8{u8(in)}
}
func u2F4(in u2) (out F4) {
	return F4{f4(in)}
}
func u2F8(in u2) (out F8) {
	return F8{f8(in)}
}
func u2Il(in u2) (out Il) {
	return Il{I(in)}
}
func u2Ul(in u2) (out Ul) {
	return Ul{U(in)}
}
func u2S(in u2) (out S) {
	return S{strconv.FormatUint(u8(in), 10)}
}
func u2B(in u2) (out B) {
	return B{in != 0}
}
func u2h(in u2) (out string) {
	return spf(4, '0', strconv.FormatUint(u8(in), 16))
}
func u2bit(in u2) (out string) {
	return fmt.Sprintf("%016b", in)
}
func u4i1(in u4) (out i1) {
	return i1(in)
}
func u4i2(in u4) (out i2) {
	return i2(in)
}
func u4i4(in u4) (out i4) {
	return i4(in)
}
func u4i8(in u4) (out i8) {
	return i8(in)
}
func u4u1(in u4) (out u1) {
	return u1(in)
}
func u4u2(in u4) (out u2) {
	return u2(in)
}
func u4u4(in u4) (out u4) {
	return u4(in)
}
func u4u8(in u4) (out u8) {
	return u8(in)
}
func u4f4(in u4) (out f4) {
	return f4(in)
}
func u4f8(in u4) (out f8) {
	return f8(in)
}
func u4I(in u4) (out I) {
	return I(in)
}
func u4U(in u4) (out U) {
	return U(in)
}
func u4s(in u4) (out s) {
	return s(in)
}
func u4b(in u4) (out b) {
	return in != 0
}
func u4I1(in u4) (out I1) {
	return I1{i1(in)}
}
func u4I2(in u4) (out I2) {
	return I2{i2(in)}
}
func u4I4(in u4) (out I4) {
	return I4{i4(in)}
}
func u4I8(in u4) (out I8) {
	return I8{i8(in)}
}
func u4U1(in u4) (out U1) {
	return U1{u1(in)}
}
func u4U2(in u4) (out U2) {
	return U2{u2(in)}
}
func u4U4(in u4) (out U4) {
	return U4{u4(in)}
}
func u4U8(in u4) (out U8) {
	return U8{u8(in)}
}
func u4F4(in u4) (out F4) {
	return F4{f4(in)}
}
func u4F8(in u4) (out F8) {
	return F8{f8(in)}
}
func u4Il(in u4) (out Il) {
	return Il{I(in)}
}
func u4Ul(in u4) (out Ul) {
	return Ul{U(in)}
}
func u4S(in u4) (out S) {
	return S{strconv.FormatUint(u8(in), 10)}
}
func u4B(in u4) (out B) {
	return B{in != 0}
}
func u4h(in u4) (out string) {
	return spf(8, '0', strconv.FormatUint(u8(in), 16))
}
func u4bit(in u4) (out string) {
	return fmt.Sprintf("%032b", in)
}
func u8i1(in u8) (out i1) {
	return i1(in)
}
func u8i2(in u8) (out i2) {
	return i2(in)
}
func u8i4(in u8) (out i4) {
	return i4(in)
}
func u8i8(in u8) (out i8) {
	return i8(in)
}
func u8u1(in u8) (out u1) {
	return u1(in)
}
func u8u2(in u8) (out u2) {
	return u2(in)
}
func u8u4(in u8) (out u4) {
	return u4(in)
}
func u8u8(in u8) (out u8) {
	return u8(in)
}
func u8f4(in u8) (out f4) {
	return f4(in)
}
func u8f8(in u8) (out f8) {
	return f8(in)
}
func u8I(in u8) (out I) {
	return I(in)
}
func u8U(in u8) (out U) {
	return U(in)
}
func u8s(in u8) (out s) {
	return s(in)
}
func u8b(in u8) (out b) {
	return in != 0
}
func u8I1(in u8) (out I1) {
	return I1{i1(in)}
}
func u8I2(in u8) (out I2) {
	return I2{i2(in)}
}
func u8I4(in u8) (out I4) {
	return I4{i4(in)}
}
func u8I8(in u8) (out I8) {
	return I8{i8(in)}
}
func u8U1(in u8) (out U1) {
	return U1{u1(in)}
}
func u8U2(in u8) (out U2) {
	return U2{u2(in)}
}
func u8U4(in u8) (out U4) {
	return U4{u4(in)}
}
func u8U8(in u8) (out U8) {
	return U8{u8(in)}
}
func u8F4(in u8) (out F4) {
	return F4{f4(in)}
}
func u8F8(in u8) (out F8) {
	return F8{f8(in)}
}
func u8Il(in u8) (out Il) {
	return Il{I(in)}
}
func u8Ul(in u8) (out Ul) {
	return Ul{U(in)}
}
func u8S(in u8) (out S) {
	return S{strconv.FormatUint(u8(in), 10)}
}
func u8B(in u8) (out B) {
	return B{in != 0}
}
func u8h(in u8) (out string) {
	return spf(16, '0', strconv.FormatUint(u8(in), 16))
}
func u8bit(in u8) (out string) {
	return fmt.Sprintf("%064b", in)
}
func f4i1(in f4) (out i1) {
	return i1(in)
}
func f4i2(in f4) (out i2) {
	return i2(in)
}
func f4i4(in f4) (out i4) {
	return i4(in)
}
func f4i8(in f4) (out i8) {
	return i8(in)
}
func f4u1(in f4) (out u1) {
	return u1(in)
}
func f4u2(in f4) (out u2) {
	return u2(in)
}
func f4u4(in f4) (out u4) {
	return u4(in)
}
func f4u8(in f4) (out u8) {
	return u8(in)
}
func f4f4(in f4) (out f4) {
	return f4(in)
}
func f4f8(in f4) (out f8) {
	return f8(in)
}
func f4I(in f4) (out I) {
	return I(in)
}
func f4U(in f4) (out U) {
	return U(in)
}
func f4s(in f4) (out s) {
	return strconv.FormatFloat(float64(in), 'g', 7, 32)
}
func f4b(in f4) (out b) {
	return f4eq(in, 0, 1e-7)
}
func f4I1(in f4) (out I1) {
	return I1{i1(in)}
}
func f4I2(in f4) (out I2) {
	return I2{i2(in)}
}
func f4I4(in f4) (out I4) {
	return I4{i4(in)}
}
func f4I8(in f4) (out I8) {
	return I8{i8(in)}
}
func f4U1(in f4) (out U1) {
	return U1{u1(in)}
}
func f4U2(in f4) (out U2) {
	return U2{u2(in)}
}
func f4U4(in f4) (out U4) {
	return U4{u4(in)}
}
func f4U8(in f4) (out U8) {
	return U8{u8(in)}
}
func f4F4(in f4) (out F4) {
	return F4{f4(in)}
}
func f4F8(in f4) (out F8) {
	return F8{f8(in)}
}
func f4Il(in f4) (out Il) {
	return Il{I(in)}
}
func f4Ul(in f4) (out Ul) {
	return Ul{U(in)}
}
func f4S(in f4) (out S) {
	return S{strconv.FormatFloat(float64(in), 'g', 7, 32)}
}
func f4B(in f4) (out B) {
	return B{f4eq(in, 0, 1e-7)}
}
func f4h(in f4) (out string) {
	return spf(8, '0', strconv.FormatUint(u8(math.Float32bits(in)), 16))
}
func f4bit(in f4) (out string) {
	return fmt.Sprintf("%032b", math.Float32bits(in))
}
func f8i1(in f8) (out i1) {
	return i1(in)
}
func f8i2(in f8) (out i2) {
	return i2(in)
}
func f8i4(in f8) (out i4) {
	return i4(in)
}
func f8i8(in f8) (out i8) {
	return i8(in)
}
func f8u1(in f8) (out u1) {
	return u1(in)
}
func f8u2(in f8) (out u2) {
	return u2(in)
}
func f8u4(in f8) (out u4) {
	return u4(in)
}
func f8u8(in f8) (out u8) {
	return u8(in)
}
func f8f4(in f8) (out f4) {
	return f4(in)
}
func f8f8(in f8) (out f8) {
	return f8(in)
}
func f8I(in f8) (out I) {
	return I(in)
}
func f8U(in f8) (out U) {
	return U(in)
}
func f8s(in f8) (out s) {
	return strconv.FormatFloat(float64(in), 'g', 16, 64)
}
func f8b(in f8) (out b) {
	return f8eq(in, 0, 1e-16)
}
func f8I1(in f8) (out I1) {
	return I1{i1(in)}
}
func f8I2(in f8) (out I2) {
	return I2{i2(in)}
}
func f8I4(in f8) (out I4) {
	return I4{i4(in)}
}
func f8I8(in f8) (out I8) {
	return I8{i8(in)}
}
func f8U1(in f8) (out U1) {
	return U1{u1(in)}
}
func f8U2(in f8) (out U2) {
	return U2{u2(in)}
}
func f8U4(in f8) (out U4) {
	return U4{u4(in)}
}
func f8U8(in f8) (out U8) {
	return U8{u8(in)}
}
func f8F4(in f8) (out F4) {
	return F4{f4(in)}
}
func f8F8(in f8) (out F8) {
	return F8{f8(in)}
}
func f8Il(in f8) (out Il) {
	return Il{I(in)}
}
func f8Ul(in f8) (out Ul) {
	return Ul{U(in)}
}
func f8S(in f8) (out S) {
	return S{strconv.FormatFloat(float64(in), 'g', 16, 64)}
}
func f8B(in f8) (out B) {
	return B{f8eq(in, 0, 1e-16)}
}
func f8h(in f8) (out string) {
	return spf(16, '0', strconv.FormatUint(u8(math.Float64bits(in)), 16))
}
func f8bit(in f8) (out string) {
	return fmt.Sprintf("%064b", math.Float64bits(in))
}
func Ii1(in I) (out i1) {
	return i1(in)
}
func Ii2(in I) (out i2) {
	return i2(in)
}
func Ii4(in I) (out i4) {
	return i4(in)
}
func Ii8(in I) (out i8) {
	return i8(in)
}
func Iu1(in I) (out u1) {
	return u1(in)
}
func Iu2(in I) (out u2) {
	return u2(in)
}
func Iu4(in I) (out u4) {
	return u4(in)
}
func Iu8(in I) (out u8) {
	return u8(in)
}
func If4(in I) (out f4) {
	return f4(in)
}
func If8(in I) (out f8) {
	return f8(in)
}
func II(in I) (out I) {
	return I(in)
}
func IU(in I) (out U) {
	return U(in)
}
func Is(in I) (out s) {
	return strconv.FormatInt(i8(in),10)
}
func Ib(in I) (out b) {
	return in != 0
}
func II1(in I) (out I1) {
	return I1{i1(in)}
}
func II2(in I) (out I2) {
	return I2{i2(in)}
}
func II4(in I) (out I4) {
	return I4{i4(in)}
}
func II8(in I) (out I8) {
	return I8{i8(in)}
}
func IU1(in I) (out U1) {
	return U1{u1(in)}
}
func IU2(in I) (out U2) {
	return U2{u2(in)}
}
func IU4(in I) (out U4) {
	return U4{u4(in)}
}
func IU8(in I) (out U8) {
	return U8{u8(in)}
}
func IF4(in I) (out F4) {
	return F4{f4(in)}
}
func IF8(in I) (out F8) {
	return F8{f8(in)}
}
func IIl(in I) (out Il) {
	return Il{I(in)}
}
func IUl(in I) (out Ul) {
	return Ul{U(in)}
}
func IS(in I) (out S) {
	return S{strconv.FormatInt(i8(in), 10)}
}
func IB(in I) (out B) {
	return B{in != 0}
}
func Ih(in I) (out string) {
	return spf(16, '0', strconv.FormatInt(i8(in), 16))
}
func Ibit(in I) (out string) {
	return fmt.Sprintf("%064b", in)
}
func Ui1(in U) (out i1) {
	return i1(in)
}
func Ui2(in U) (out i2) {
	return i2(in)
}
func Ui4(in U) (out i4) {
	return i4(in)
}
func Ui8(in U) (out i8) {
	return i8(in)
}
func Uu1(in U) (out u1) {
	return u1(in)
}
func Uu2(in U) (out u2) {
	return u2(in)
}
func Uu4(in U) (out u4) {
	return u4(in)
}
func Uu8(in U) (out u8) {
	return u8(in)
}
func Uf4(in U) (out f4) {
	return f4(in)
}
func Uf8(in U) (out f8) {
	return f8(in)
}
func UI(in U) (out I) {
	return I(in)
}
func UU(in U) (out U) {
	return U(in)
}
func Us(in U) (out s) {
	return strconv.FormatUint(u8(in), 10)
}
func Ub(in U) (out b) {
	return in != 0
}
func UI1(in U) (out I1) {
	return I1{i1(in)}
}
func UI2(in U) (out I2) {
	return I2{i2(in)}
}
func UI4(in U) (out I4) {
	return I4{i4(in)}
}
func UI8(in U) (out I8) {
	return I8{i8(in)}
}
func UU1(in U) (out U1) {
	return U1{u1(in)}
}
func UU2(in U) (out U2) {
	return U2{u2(in)}
}
func UU4(in U) (out U4) {
	return U4{u4(in)}
}
func UU8(in U) (out U8) {
	return U8{u8(in)}
}
func UF4(in U) (out F4) {
	return F4{f4(in)}
}
func UF8(in U) (out F8) {
	return F8{f8(in)}
}
func UIl(in U) (out Il) {
	return Il{I(in)}
}
func UUl(in U) (out Ul) {
	return Ul{U(in)}
}
func US(in U) (out S) {
	return S{strconv.FormatUint(u8(in), 10)}
}
func UB(in U) (out B) {
	return B{in != 0}
}
func Uh(in U) (out string) {
	return spf(16, '0', strconv.FormatUint(u8(in), 10))
}
func Ubit(in U) (out string) {
	return fmt.Sprintf("%064b", in)
}
func si1(in s) (out i1) {
	val, _ := strconv.ParseInt(in, 10, 32)
	return i1(val)
}
func si2(in s) (out i2) {
	val, _ := strconv.ParseInt(in, 10, 32)
	return i2(val)
}
func si4(in s) (out i4) {
	val, _ := strconv.ParseInt(in, 10, 32)
	return i4(val)
}
func si8(in s) (out i8) {
	val, _ := strconv.ParseInt(in, 10, 64)
	return i8(val)
}
func su1(in s) (out u1) {
	val, _ := strconv.ParseUint(in, 10, 32)
	return u1(val)
}
func su2(in s) (out u2) {
	val, _ := strconv.ParseUint(in, 10, 32)
	return u2(val)
}
func su4(in s) (out u4) {
	val, _ := strconv.ParseUint(in, 10, 32)
	return u4(val)
}
func su8(in s) (out u8) {
	val, _ := strconv.ParseUint(in, 10, 64)
	return u8(val)
}
func sf4(in s) (out f4) {
	val, _ := strconv.ParseFloat(in, 32)
	return f4(val)
}
func sf8(in s) (out f8) {
	val, _ := strconv.ParseFloat(in, 64)
	return f8(val)
}
func sI(in s) (out I) {
	val, _ := strconv.ParseInt(in, 10, 64)
	return I(val)
}
func sU(in s) (out U) {
	val, _ := strconv.ParseUint(in, 10, 64)
	return U(val)
}
func ss(in s) (out s) {
	return s(in)
}
func sb(in s) (out b) {
	if in == "true" {
		return true
	}
	return false
}
func sI1(in s) (out I1) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseInt(s(tv), 10, 32)
				out = append(out, i1(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sI2(in s) (out I2) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseInt(s(tv), 10, 32)
				out = append(out, i2(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sI4(in s) (out I4) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseInt(s(tv), 10, 32)
				out = append(out, i4(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sI8(in s) (out I8) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseInt(s(tv), 10, 64)
				out = append(out, i8(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sU1(in s) (out U1) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseUint(s(tv), 10, 32)
				out = append(out, u1(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sU2(in s) (out U2) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseUint(s(tv), 10, 32)
				out = append(out, u2(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sU4(in s) (out U4) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseUint(s(tv), 10, 32)
				out = append(out, u4(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sU8(in s) (out U8) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseUint(s(tv), 10, 64)
				out = append(out, u8(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sF4(in s) (out F4) {
	tv := []byte{}
	bhavedot := false
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
			if bhavedot == false && i+1 < len(in) && in[i+1] == '.' {
				tv = append(tv, '.')
				i += 1
			}
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseFloat(s(tv), 32)
				out = append(out, f4(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sF8(in s) (out F8) {
	tv := []byte{}
	bhavedot := false
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
			if bhavedot == false && i+1 < len(in) && in[i+1] == '.' {
				tv = append(tv, '.')
				i += 1
			}
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseFloat(s(tv), 64)
				out = append(out, f8(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sIl(in s) (out Il) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseInt(s(tv), 10, 64)
				out = append(out, I(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sUl(in s) (out Ul) {
	tv := []byte{}
	for i := 0; i < len(in); i += 1 {
		if isd(in[i]) {
			tv = append(tv, in[i])
		} else {
			if len(tv) > 0 {
				val, _ := strconv.ParseUint(s(tv), 10, 64)
				out = append(out, U(val))
				tv = tv[:0]
			}
		}
	}
	return out
}
func sS(in s) (out S) {
	return S{(in)}
}
func sB(in s) (out B) {
	return B{in == "true"}
}
func sh(in s) (out string) {
	val := []byte{}
	for i := 0; i < len(in); i += 1 {
		val = append(val, U1(fmt.Sprintf("%02x", in[i]))...)
	}
	return s(val)
}
func sbit(in s) (out string) {
	val := []byte{}
	for i := 0; i < len(in); i += 1 {
		val = append(val, U1(fmt.Sprintf("%08b", in[i]))...)
	}
	return s(val)
}
func bi1(in b) (out i1) {
	if in {
		return 1
	}
	return 0
}
func bi2(in b) (out i2) {
	if in {
		return 1
	}
	return 0
}
func bi4(in b) (out i4) {
	if in {
		return 1
	}
	return 0
}
func bi8(in b) (out i8) {
	if in {
		return 1
	}
	return 0
}
func bu1(in b) (out u1) {
	if in {
		return 1
	}
	return 0
}
func bu2(in b) (out u2) {
	if in {
		return 1
	}
	return 0
}
func bu4(in b) (out u4) {
	if in {
		return 1
	}
	return 0
}
func bu8(in b) (out u8) {
	if in {
		return 1
	}
	return 0
}
func bf4(in b) (out f4) {
	if in {
		return 1
	}
	return 0
}
func bf8(in b) (out f8) {
	if in {
		return 1
	}
	return 0
}
func bI(in b) (out I) {
	if in {
		return 1
	}
	return 0
}
func bU(in b) (out U) {
	if in {
		return 1
	}
	return 0
}
func bs(in b) (out s) {
	if in {
		return "true"
	} else {
		return "false"
	}
}
func bb(in b) (out b) {
	return b(in)
}
func bI1(in b) (out I1) {
	if in {
		return I1{1}
	}
	return I1{0}
}
func bI2(in b) (out I2) {
	if in {
		return I2{1}
	}
	return I2{0}
}
func bI4(in b) (out I4) {
	if in {
		return I4{1}
	}
	return I4{0}
}
func bI8(in b) (out I8) {
	if in {
		return I8{1}
	}
	return I8{0}
}
func bU1(in b) (out U1) {
	if in {
		return U1{1}
	}
	return U1{0}
}
func bU2(in b) (out U2) {
	if in {
		return U2{1}
	}
	return U2{0}
}
func bU4(in b) (out U4) {
	if in {
		return U4{1}
	}
	return U4{0}
}
func bU8(in b) (out U8) {
	if in {
		return U8{1}
	}
	return U8{0}
}
func bF4(in b) (out F4) {
	if in {
		return F4{1}
	}
	return F4{0}
}
func bF8(in b) (out F8) {
	if in {
		return F8{1}
	}
	return F8{0}
}
func bIl(in b) (out Il) {
	if in {
		return Il{1}
	}
	return Il{0}
}
func bUl(in b) (out Ul) {
	if in {
		return Ul{1}
	}
	return Ul{0}
}
func bS(in b) (out S) {
	if in {
		return S{"true"}
	}
	return S{"false"}
}
func bB(in b) (out B) {
	return B{in}
}
func bh(in b) (out string) {
	if in {
		return "01"
	}
	return "00"
}
func bbit(in b) (out string) {
	if in {
		return "00000001"
	}
	return "00000000"
}
func I1i1(in I1) (out i1) {
	if len(in) == 1 {
		return in[0]
	}
	panic("error parameter")
	return out
}
func I1i2(in I1) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("error parameter")
	return out
}
func I1i4(in I1) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("error parameter")
	return out
}
func I1i8(in I1) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("error parameter")
	return out
}
func I1u1(in I1) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("error parameter")
	return out
}
func I1u2(in I1) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("error parameter")
	return out
}
func I1u4(in I1) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("error parameter")
	return out
}
func I1u8(in I1) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("error parameter")
	return out
}
func I1f4(in I1) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("error parameter")
	return out
}
func I1f8(in I1) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("error parameter")
	return out
}
func I1I(in I1) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("error parameter")
	return out
}
func I1U(in I1) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("error parameter")
	return out
}
func I1s(in I1) (out s) {
	if len(in) == 1 {
		return strconv.FormatInt(i8(in[0]), 10)
	}
	panic("error parameter")
	return out
}
func I1b(in I1) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("error parameter")
	return out
}
func I1I1(in I1) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func I1I2(in I1) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func I1I4(in I1) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func I1I8(in I1) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func I1U1(in I1) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func I1U2(in I1) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func I1U4(in I1) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func I1U8(in I1) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func I1F4(in I1) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func I1F8(in I1) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func I1Il(in I1) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func I1Ul(in I1) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func I1S(in I1) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatInt(i8(in[i]), 10))
	}
	return out
}
func I1B(in I1) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func I1h(in I1) (out string) {
	var outv []byte
	for i := 0; i < len(in); i += 1 {
		outv = append(outv, U1(i1h(in[i]))...)
	}
	return out
}
func I1bit(in I1) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i1bit(in[i]))...)
	}
	return s(ov)
}
func I2i1(in I2) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func I2i2(in I2) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func I2i4(in I2) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func I2i8(in I2) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func I2u1(in I2) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func I2u2(in I2) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func I2u4(in I2) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func I2u8(in I2) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func I2f4(in I2) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func I2f8(in I2) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func I2I(in I2) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func I2U(in I2) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func I2s(in I2) (out s) {
	if len(in) == 1 {
		return strconv.FormatInt(i8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func I2b(in I2) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func I2I1(in I2) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func I2I2(in I2) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func I2I4(in I2) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func I2I8(in I2) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func I2U1(in I2) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func I2U2(in I2) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func I2U4(in I2) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func I2U8(in I2) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func I2F4(in I2) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func I2F8(in I2) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func I2Il(in I2) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func I2Ul(in I2) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func I2S(in I2) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatInt(i8(in[i]), 10))
	}
	return out
}
func I2B(in I2) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func I2h(in I2) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i2h(in[i]))...)
	}
	return s(ov)
}
func I2bit(in I2) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i2bit(in[i]))...)
	}
	return s(ov)
}
func I4i1(in I4) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func I4i2(in I4) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func I4i4(in I4) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func I4i8(in I4) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func I4u1(in I4) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func I4u2(in I4) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func I4u4(in I4) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func I4u8(in I4) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func I4f4(in I4) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func I4f8(in I4) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func I4I(in I4) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func I4U(in I4) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func I4s(in I4) (out s) {
	if len(in) == 1 {
		return strconv.FormatInt(i8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func I4b(in I4) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func I4I1(in I4) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func I4I2(in I4) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func I4I4(in I4) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func I4I8(in I4) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func I4U1(in I4) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func I4U2(in I4) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func I4U4(in I4) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func I4U8(in I4) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func I4F4(in I4) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func I4F8(in I4) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func I4Il(in I4) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func I4Ul(in I4) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func I4S(in I4) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatInt(i8(in[i]), 10))
	}
	return out
}
func I4B(in I4) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func I4h(in I4) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i4h(in[i]))...)
	}
	return s(ov)
}
func I4bit(in I4) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i4bit(in[i]))...)
	}
	return s(ov)
}
func I8i1(in I8) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func I8i2(in I8) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func I8i4(in I8) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func I8i8(in I8) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func I8u1(in I8) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func I8u2(in I8) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func I8u4(in I8) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func I8u8(in I8) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func I8f4(in I8) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func I8f8(in I8) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func I8I(in I8) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func I8U(in I8) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func I8s(in I8) (out s) {
	if len(in) == 1 {
		return strconv.FormatInt(i8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func I8b(in I8) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func I8I1(in I8) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func I8I2(in I8) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func I8I4(in I8) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func I8I8(in I8) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func I8U1(in I8) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func I8U2(in I8) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func I8U4(in I8) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func I8U8(in I8) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func I8F4(in I8) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func I8F8(in I8) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func I8Il(in I8) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func I8Ul(in I8) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func I8S(in I8) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatInt(i8(in[i]), 10))
	}
	return out
}
func I8B(in I8) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func I8h(in I8) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i8h(in[i]))...)
	}
	return s(ov)
}
func I8bit(in I8) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(i8bit(in[i]))...)
	}
	return s(ov)
}
func U1i1(in U1) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func U1i2(in U1) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func U1i4(in U1) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func U1i8(in U1) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func U1u1(in U1) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func U1u2(in U1) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func U1u4(in U1) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func U1u8(in U1) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func U1f4(in U1) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func U1f8(in U1) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func U1I(in U1) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func U1U(in U1) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func U1s(in U1) (out s) {
	if len(in) == 1 {
		return strconv.FormatUint(u8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func U1b(in U1) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func U1I1(in U1) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func U1I2(in U1) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func U1I4(in U1) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func U1I8(in U1) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func U1U1(in U1) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func U1U2(in U1) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func U1U4(in U1) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func U1U8(in U1) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func U1F4(in U1) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func U1F8(in U1) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func U1Il(in U1) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func U1Ul(in U1) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func U1S(in U1) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatUint(u8(in[i]), 10))
	}
	return out
}
func U1B(in U1) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func U1h(in U1) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u1h(in[i]))...)
	}
	return s(ov)
}
func U1bit(in U1) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u1bit(in[i]))...)
	}
	return s(ov)
}
func U2i1(in U2) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func U2i2(in U2) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func U2i4(in U2) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func U2i8(in U2) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func U2u1(in U2) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func U2u2(in U2) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func U2u4(in U2) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func U2u8(in U2) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func U2f4(in U2) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func U2f8(in U2) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func U2I(in U2) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func U2U(in U2) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func U2s(in U2) (out s) {
	if len(in) == 1 {
		return strconv.FormatUint(u8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func U2b(in U2) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func U2I1(in U2) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func U2I2(in U2) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func U2I4(in U2) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func U2I8(in U2) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func U2U1(in U2) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func U2U2(in U2) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func U2U4(in U2) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func U2U8(in U2) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func U2F4(in U2) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func U2F8(in U2) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func U2Il(in U2) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func U2Ul(in U2) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func U2S(in U2) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatUint(u8(in[i]), 10))
	}
	return out
}
func U2B(in U2) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func U2h(in U2) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u2h(in[i]))...)
	}
	return s(ov)
}
func U2bit(in U2) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u2bit(in[i]))...)
	}
	return s(ov)
}
func U4i1(in U4) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func U4i2(in U4) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func U4i4(in U4) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func U4i8(in U4) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func U4u1(in U4) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func U4u2(in U4) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func U4u4(in U4) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func U4u8(in U4) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func U4f4(in U4) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func U4f8(in U4) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func U4I(in U4) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func U4U(in U4) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func U4s(in U4) (out s) {
	if len(in) == 1 {
		return strconv.FormatUint(u8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func U4b(in U4) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func U4I1(in U4) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func U4I2(in U4) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func U4I4(in U4) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func U4I8(in U4) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func U4U1(in U4) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func U4U2(in U4) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func U4U4(in U4) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func U4U8(in U4) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func U4F4(in U4) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func U4F8(in U4) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func U4Il(in U4) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func U4Ul(in U4) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func U4S(in U4) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatUint(u8(in[i]), 10))
	}
	return out
}
func U4B(in U4) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func U4h(in U4) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u4h(in[i]))...)
	}
	return s(ov)
}
func U4bit(in U4) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u4bit(in[i]))...)
	}
	return s(ov)
}
func U8i1(in U8) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func U8i2(in U8) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func U8i4(in U8) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func U8i8(in U8) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func U8u1(in U8) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func U8u2(in U8) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func U8u4(in U8) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func U8u8(in U8) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func U8f4(in U8) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func U8f8(in U8) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func U8I(in U8) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func U8U(in U8) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func U8s(in U8) (out s) {
	if len(in) == 1 {
		return strconv.FormatUint(u8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func U8b(in U8) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func U8I1(in U8) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func U8I2(in U8) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func U8I4(in U8) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func U8I8(in U8) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func U8U1(in U8) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func U8U2(in U8) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func U8U4(in U8) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func U8U8(in U8) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func U8F4(in U8) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func U8F8(in U8) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func U8Il(in U8) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func U8Ul(in U8) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func U8S(in U8) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatUint(u8(in[i]), 10))
	}
	return out
}
func U8B(in U8) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func U8h(in U8) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u8h(in[i]))...)
	}
	return s(ov)
}
func U8bit(in U8) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u8bit(in[i]))...)
	}
	return s(ov)
}
func F4i1(in F4) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func F4i2(in F4) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func F4i4(in F4) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func F4i8(in F4) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func F4u1(in F4) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func F4u2(in F4) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func F4u4(in F4) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func F4u8(in F4) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func F4f4(in F4) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func F4f8(in F4) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func F4I(in F4) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func F4U(in F4) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func F4s(in F4) (out s) {
	if len(in) == 1 {
		return strconv.FormatFloat(f8(in[0]), 'g', 7, 32)
	}
	panic("parameter error")
	return out
}
func F4b(in F4) (out b) {
	if len(in) == 1 {
		return !f4eq(in[0], 0, 1e-7)
	}
	panic("parameter error")
	return out
}
func F4I1(in F4) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func F4I2(in F4) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func F4I4(in F4) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func F4I8(in F4) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func F4U1(in F4) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func F4U2(in F4) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func F4U4(in F4) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func F4U8(in F4) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func F4F4(in F4) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func F4F8(in F4) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func F4Il(in F4) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func F4Ul(in F4) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func F4S(in F4) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatUint(u8(in[i]), 10))
	}
	return out
}
func F4B(in F4) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func F4h(in F4) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(f4h(in[i]))...)
	}
	return s(ov)
}
func F4bit(in F4) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(f4bit(in[i]))...)
	}
	return s(ov)
}
func F8i1(in F8) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func F8i2(in F8) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func F8i4(in F8) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func F8i8(in F8) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func F8u1(in F8) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func F8u2(in F8) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func F8u4(in F8) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func F8u8(in F8) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func F8f4(in F8) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func F8f8(in F8) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func F8I(in F8) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func F8U(in F8) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func F8s(in F8) (out s) {
	if len(in) == 1 {
		return strconv.FormatFloat(f8(in[0]), 'g', 16, 64)
	}
	panic("parameter error")
	return out
}
func F8b(in F8) (out b) {
	if len(in) == 1 {
		return !f8eq(in[0], 0, 1e-16)
	}
	panic("parameter error")
	return out
}
func F8I1(in F8) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	panic("parameter error")
	return out
}
func F8I2(in F8) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	panic("parameter error")
	return out
}
func F8I4(in F8) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	panic("parameter error")
	return out
}
func F8I8(in F8) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	panic("parameter error")
	return out
}
func F8U1(in F8) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	panic("parameter error")
	return out
}
func F8U2(in F8) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	panic("parameter error")
	return out
}
func F8U4(in F8) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	panic("parameter error")
	return out
}
func F8U8(in F8) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	panic("parameter error")
	return out
}
func F8F4(in F8) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	panic("parameter error")
	return out
}
func F8F8(in F8) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	panic("parameter error")
	return out
}
func F8Il(in F8) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	panic("parameter error")
	return out
}
func F8Ul(in F8) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	panic("parameter error")
	return out
}
func F8S(in F8) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatFloat(f8(in[i]), 'g', 16, 64))
	}
	panic("parameter error")
	return out
}
func F8B(in F8) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	panic("parameter error")
	return out
}
func F8h(in F8) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(u8h(math.Float64bits(in[i])))...)
	}
	panic("parameter error")
	return out
}
func F8bit(in F8) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(f8bit(in[i]))...)
	}
	panic("parameter error")
	return out
}
func Ili1(in Il) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func Ili2(in Il) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func Ili4(in Il) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func Ili8(in Il) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func Ilu1(in Il) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func Ilu2(in Il) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func Ilu4(in Il) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func Ilu8(in Il) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func Ilf4(in Il) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func Ilf8(in Il) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func IlI(in Il) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func IlU(in Il) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func Ils(in Il) (out s) {
	if len(in) == 1 {
		return strconv.FormatInt(i8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func Ilb(in Il) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func IlI1(in Il) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func IlI2(in Il) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func IlI4(in Il) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func IlI8(in Il) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func IlU1(in Il) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func IlU2(in Il) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func IlU4(in Il) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func IlU8(in Il) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func IlF4(in Il) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func IlF8(in Il) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func IlIl(in Il) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func IlUl(in Il) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func IlS(in Il) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatInt(i8(in[i]), 10))
	}
	return out
}
func IlB(in Il) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func Ilh(in Il) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(Ih(in[i]))...)
	}
	return s(ov)
}
func Ilbit(in Il) (out string) {
	var ov []byte
	for i := 0; i < len(in); i += 1 {
		ov = append(ov, U1(Ibit(in[i]))...)
	}
	return s(ov)
}
func Uli1(in Ul) (out i1) {
	if len(in) == 1 {
		return i1(in[0])
	}
	panic("parameter error")
	return out
}
func Uli2(in Ul) (out i2) {
	if len(in) == 1 {
		return i2(in[0])
	}
	panic("parameter error")
	return out
}
func Uli4(in Ul) (out i4) {
	if len(in) == 1 {
		return i4(in[0])
	}
	panic("parameter error")
	return out
}
func Uli8(in Ul) (out i8) {
	if len(in) == 1 {
		return i8(in[0])
	}
	panic("parameter error")
	return out
}
func Ulu1(in Ul) (out u1) {
	if len(in) == 1 {
		return u1(in[0])
	}
	panic("parameter error")
	return out
}
func Ulu2(in Ul) (out u2) {
	if len(in) == 1 {
		return u2(in[0])
	}
	panic("parameter error")
	return out
}
func Ulu4(in Ul) (out u4) {
	if len(in) == 1 {
		return u4(in[0])
	}
	panic("parameter error")
	return out
}
func Ulu8(in Ul) (out u8) {
	if len(in) == 1 {
		return u8(in[0])
	}
	panic("parameter error")
	return out
}
func Ulf4(in Ul) (out f4) {
	if len(in) == 1 {
		return f4(in[0])
	}
	panic("parameter error")
	return out
}
func Ulf8(in Ul) (out f8) {
	if len(in) == 1 {
		return f8(in[0])
	}
	panic("parameter error")
	return out
}
func UlI(in Ul) (out I) {
	if len(in) == 1 {
		return I(in[0])
	}
	panic("parameter error")
	return out
}
func UlU(in Ul) (out U) {
	if len(in) == 1 {
		return U(in[0])
	}
	panic("parameter error")
	return out
}
func Uls(in Ul) (out s) {
	if len(in) == 1 {
		return strconv.FormatUint(u8(in[0]), 10)
	}
	panic("parameter error")
	return out
}
func Ulb(in Ul) (out b) {
	if len(in) == 1 {
		return in[0] != 0
	}
	panic("parameter error")
	return out
}
func UlI1(in Ul) (out I1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i1(in[i]))
	}
	return out
}
func UlI2(in Ul) (out I2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i2(in[i]))
	}
	return out
}
func UlI4(in Ul) (out I4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i4(in[i]))
	}
	return out
}
func UlI8(in Ul) (out I8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, i8(in[i]))
	}
	return out
}
func UlU1(in Ul) (out U1) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u1(in[i]))
	}
	return out
}
func UlU2(in Ul) (out U2) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u2(in[i]))
	}
	return out
}
func UlU4(in Ul) (out U4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u4(in[i]))
	}
	return out
}
func UlU8(in Ul) (out U8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, u8(in[i]))
	}
	return out
}
func UlF4(in Ul) (out F4) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f4(in[i]))
	}
	return out
}
func UlF8(in Ul) (out F8) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, f8(in[i]))
	}
	return out
}
func UlIl(in Ul) (out Il) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, I(in[i]))
	}
	return out
}
func UlUl(in Ul) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, U(in[i]))
	}
	return out
}
func UlS(in Ul) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, strconv.FormatUint(u8(in[i]), 10))
	}
	return out
}
func UlB(in Ul) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] != 0)
	}
	return out
}
func Ulh(in Ul) (out string) {
	if len(in) == 1 {
		return Uh(in[0])
	}
	return out
}
func Ulbit(in Ul) (out string) {
	if len(in) == 1 {
		return Ubit(in[0])
	}
	return out
}
func Si1(in S) (out i1) {
	if len(in) == 1 {
		val, _ := strconv.ParseInt(in[0], 10, 32)
		return i1(val)
	}
	panic("parameter error")
	return out
}
func Si2(in S) (out i2) {
	if len(in) == 1 {
		val, _ := strconv.ParseInt(in[0], 10, 32)
		return i2(val)
	}
	panic("parameter error")
	return out
}
func Si4(in S) (out i4) {
	if len(in) == 1 {
		val, _ := strconv.ParseInt(in[0], 10, 32)
		return i4(val)
	}
	panic("parameter error")
	return out
}
func Si8(in S) (out i8) {
	if len(in) == 1 {
		val, _ := strconv.ParseInt(in[0], 10, 64)
		return i8(val)
	}
	panic("parameter error")
	return out
}
func Su1(in S) (out u1) {
	if len(in) == 1 {
		val, _ := strconv.ParseUint(in[0], 10, 32)
		return u1(val)
	}
	panic("parameter error")
	return out
}
func Su2(in S) (out u2) {
	if len(in) == 1 {
		val, _ := strconv.ParseUint(in[0], 10, 32)
		return u2(val)
	}
	panic("parameter error")
	return out
}
func Su4(in S) (out u4) {
	if len(in) == 1 {
		val, _ := strconv.ParseUint(in[0], 10, 32)
		return u4(val)
	}
	panic("parameter error")
	return out
}
func Su8(in S) (out u8) {
	if len(in) == 1 {
		val, _ := strconv.ParseUint(in[0], 10, 64)
		return u8(val)
	}
	panic("parameter error")
	return out
}
func Sf4(in S) (out f4) {
	if len(in) == 1 {
		val, _ := strconv.ParseFloat(in[0], 32)
		return f4(val)
	}
	panic("parameter error")
	return out
}
func Sf8(in S) (out f8) {
	if len(in) == 1 {
		val, _ := strconv.ParseFloat(in[0], 64)
		return f8(val)
	}
	panic("parameter error")
	return out
}
func SI(in S) (out I) {
	if len(in) == 1 {
		val, _ := strconv.ParseInt(in[0], 10, 64)
		return I(val)
	}
	panic("parameter error")
	return out
}
func SU(in S) (out U) {
	if len(in) == 1 {
		val, _ := strconv.ParseUint(in[0], 10, 64)
		return U(val)
	}
	panic("parameter error")
	return out
}
func Ss(in S) (out s) {
	if len(in) == 1 {
		return in[0]
	}
	panic("parameter error")
	return out
}
func Sb(in S) (out b) {
	if len(in) == 1 {
		return in[0] == "true"
	}
	panic("parameter error")
	return out
}
func SI1(in S) (out I1) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseInt(in[i], 10, 32)
		out = append(out, i1(val))
	}
	return out
}
func SI2(in S) (out I2) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseInt(in[i], 10, 32)
		out = append(out, i2(val))
	}
	return out
}
func SI4(in S) (out I4) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseInt(in[i], 10, 32)
		out = append(out, i4(val))
	}
	return out
}
func SI8(in S) (out I8) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseInt(in[i], 10, 64)
		out = append(out, i8(val))
	}
	return out
}
func SU1(in S) (out U1) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseUint(in[i], 10, 32)
		out = append(out, u1(val))
	}
	return out
}
func SU2(in S) (out U2) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseUint(in[i], 10, 32)
		out = append(out, u2(val))
	}
	return out
}
func SU4(in S) (out U4) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseUint(in[i], 10, 32)
		out = append(out, u4(val))
	}
	return out
}
func SU8(in S) (out U8) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseUint(in[i], 10, 64)
		out = append(out, u8(val))
	}
	return out
}
func SF4(in S) (out F4) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseFloat(in[i], 32)
		out = append(out, f4(val))
	}
	return out
}
func SF8(in S) (out F8) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseFloat(in[i], 64)
		out = append(out, f8(val))
	}
	return out
}
func SIl(in S) (out Il) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseInt(in[i], 10, 64)
		out = append(out, I(val))
	}
	return out
}
func SUl(in S) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		val, _ := strconv.ParseUint(in[i], 10, 64)
		out = append(out, U(val))
	}
	return out
}
func SS(in S) (out S) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i])
	}
	return out
}
func SB(in S) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i] == "true")
	}
	return out
}
func Sh(in S) (out string) {
	if len(in) == 1 {
		val := []byte{}
		for i := 0; i < len(in); i += 1 {
			val = append(val, U1(fmt.Sprintf("%02x", in[0]))...)
		}
		return s(val)
	}
	panic("parameter error")
	return out
}
func Sbit(in S) (out string) {
	if len(in) == 1 {
		val := []byte{}
		for i := 0; i < len(in); i += 1 {
			val = append(val, U1(fmt.Sprintf("%08b", in[0]))...)
		}
		return s(val)
	}
	panic("parameter error")
	return out
}
func Bi1(in B) (out i1) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bi2(in B) (out i2) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bi4(in B) (out i4) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bi8(in B) (out i8) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bu1(in B) (out u1) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bu2(in B) (out u2) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bu4(in B) (out u4) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bu8(in B) (out u8) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bf4(in B) (out f4) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bf8(in B) (out f8) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func BI(in B) (out I) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func BU(in B) (out U) {
	if len(in) == 1 {
		if in[0] {
			return 1
		}
		return 0
	}
	panic("parameter error")
	return out
}
func Bs(in B) (out s) {
	if len(in) == 1 {
		if in[0] {
			return "true"
		}
		return "false"
	}
	panic("parameter error")
	return out
}
func Bb(in B) (out b) {
	if len(in) == 1 {
		return in[0]
	}
	panic("parameter error")
	return out
}
func BI1(in B) (out I1) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BI2(in B) (out I2) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BI4(in B) (out I4) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BI8(in B) (out I8) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BU1(in B) (out U1) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BU2(in B) (out U2) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BU4(in B) (out U4) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BU8(in B) (out U8) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BF4(in B) (out F4) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BF8(in B) (out F8) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BIl(in B) (out Il) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BUl(in B) (out Ul) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, 1)
		} else {
			out = append(out, 0)
		}
	}
	return out
}
func BS(in B) (out S) {
	for i := 0; i < len(in); i += 1 {
		if in[i] {
			out = append(out, "true")
		} else {
			out = append(out, "false")
		}
	}
	return out
}
func BB(in B) (out B) {
	for i := 0; i < len(in); i += 1 {
		out = append(out, in[i])
	}
	return out
}
func Bh(in B) (out string) {
	if len(in) == 1 {
		if in[0] {
			return "01"
		}
		return "00"
	}
	panic("parameter error")
	return out
}
func Bbit(in B) (out string) {
	if len(in) == 1 {
		if in[0] {
			return "00000001"
		}
		return "00000000"
	}
	panic("parameter error")
	return out
}
func hi1(in string) (out i1) {
	val, _ := strconv.ParseUint(in, 16, 32)
	return i1(val)
}
func hi2(in string) (out i2) {
	val, _ := strconv.ParseUint(in, 16, 32)
	return i2(val)
}
func hi4(in string) (out i4) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return i4(val)
}
func hi8(in string) (out i8) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return i8(val)
}
func hu1(in string) (out u1) {
	val, _ := strconv.ParseUint(in, 16, 32)
	return u1(val)
}
func hu2(in string) (out u2) {
	val, _ := strconv.ParseUint(in, 16, 32)
	return u2(val)
}
func hu4(in string) (out u4) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return u4(val)
}
func hu8(in string) (out u8) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return u8(val)
}
func hf4(in string) (out f4) {
	val, _ := strconv.ParseUint(in, 16, 32)
	return math.Float32frombits(uint32(val))
}
func hf8(in string) (out f8) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return math.Float64frombits(val)
}
func hI(in string) (out I) {
	val, _ := strconv.ParseInt(in, 16, 64)
	return I(val)
}
func hU(in string) (out U) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return U(val)
}
func hs(in string) (out s) {
	sval := []byte{}
	for i := 0; i < len(in); i += 2 {
		val, _ := strconv.ParseUint(in[i:i+2], 16, 32)
		sval = append(sval, uint8(val))
	}
	return s(sval)
}
func hb(in string) (out b) {
	if in == "1" {
		return true
	}
	return false
}
func hI1(in string) (out I1) {
	val, _ := strconv.ParseInt(in, 10, 32)
	return I1{i1(val)}
}
func hI2(in string) (out I2) {
	val, _ := strconv.ParseInt(in, 10, 32)
	return I2{i2(val)}
}
func hI4(in string) (out I4) {
	val, _ := strconv.ParseInt(in, 10, 32)
	return I4{i4(val)}
}
func hI8(in string) (out I8) {
	val, _ := strconv.ParseInt(in, 10, 64)
	return I8{i8(val)}
}
func hU1(in string) (out U1) {
	val, _ := strconv.ParseUint(in, 10, 32)
	return U1{u1(val)}
}
func hU2(in string) (out U2) {
	val, _ := strconv.ParseUint(in, 10, 32)
	return U2{u2(val)}
}
func hU4(in string) (out U4) {
	val, _ := strconv.ParseUint(in, 10, 32)
	return U4{u4(val)}
}
func hU8(in string) (out U8) {
	val, _ := strconv.ParseUint(in, 10, 64)
	return U8{u8(val)}
}
func hF4(in string) (out F4) {
	val, _ := strconv.ParseFloat(in, 32)
	return F4{f4(val)}
}
func hF8(in string) (out F8) {
	val, _ := strconv.ParseFloat(in, 64)
	return F8{f8(val)}
}
func hIl(in string) (out Il) {
	val, _ := strconv.ParseInt(in, 16, 64)
	return Il{I(val)}
}
func hUl(in string) (out Ul) {
	val, _ := strconv.ParseUint(in, 16, 64)
	return Ul{U(val)}
}
func hS(in string) (out S) {
	sval := []byte{}
	for i := 0; i < len(in); i += 2 {
		val, _ := strconv.ParseUint(in[i:i+2], 16, 32)
		sval = append(sval, uint8(val))
	}
	return S{s(sval)}
}
func hB(in string) (out B) {
	if in == "1" {
		return B{true}
	} else {
		return B{false}
	}
}
func hh(in string) (out string) {
	return in
}
func hbit(in string) (out string) {
	sval := []byte{}
	for i := 0; i < len(in); i += 2 {
		val, _ := strconv.ParseUint(in[i:i+2], 16, 32)
		sval = append(sval, U1(fmt.Sprintf("%08b", val))...)
	}
	return s(sval)
}
func biti1(in string) (out i1) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func biti2(in string) (out i2) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func biti4(in string) (out i4) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func biti8(in string) (out i8) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func bitu1(in string) (out u1) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func bitu2(in string) (out u2) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func bitu4(in string) (out u4) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func bitu8(in string) (out u8) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func bitf4(in string) (out f4) {
	bval := u4(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return math.Float32frombits(bval)
}
func bitf8(in string) (out f8) {
	bval := u8(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return math.Float64frombits(bval)
}
func bitI(in string) (out I) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}
func bitU(in string) (out U) {
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			out |= 1 << (len(in) - i)
		}
	}
	return out
}

//	func bits(in string)(out s) {
//		for i:=len(in)-1;i>=0;i-=1 {
//			if in[i]=='1' {
//				out|=1<<(len(in)-i)
//			}
//		}
//		return out
//	}
func bitb(in string) (out b) {
	if in == "1" {
		return true
	}
	return false
}
func bitI1(in string) (out I1) {
	bval := i1(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return I1{bval}
}
func bitI2(in string) (out I2) {
	bval := i2(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return I2{bval}
}
func bitI4(in string) (out I4) {
	bval := i4(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return I4{bval}
}
func bitI8(in string) (out I8) {
	bval := i8(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return I8{bval}
}
func bitU1(in string) (out U1) {
	bval := u1(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return U1{bval}
}
func bitU2(in string) (out U2) {
	bval := u2(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return U2{bval}
}
func bitU4(in string) (out U4) {
	bval := u4(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return U4{bval}
}
func bitU8(in string) (out U8) {
	bval := u8(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return U8{bval}
}
func bitF4(in string) (out F4) {
	bval := u4(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return F4{math.Float32frombits(bval)}
}
func bitF8(in string) (out F8) {
	bval := u8(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return F8{math.Float64frombits(bval)}
}
func bitIl(in string) (out Il) {
	bval := I(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return Il{bval}
}
func bitUl(in string) (out Ul) {
	bval := U(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return Ul{bval}
}
func bitS(in string) (out S) {
	return S{in}
}
func bitB(in string) (out B) {
	return B{in == "1"}
}
func bith(in string) (out string) {
	bval := u8(0)
	for i := len(in) - 1; i >= 0; i -= 1 {
		if in[i] == '1' {
			bval |= 1 << (len(in) - i)
		}
	}
	return fmt.Sprintf("%x", bval)
}
func bitbit(in string) (out string) {
	return in
}

// check
func ck(a, b any) {
	av := fmt.Sprintf("%v", a)
	bv := fmt.Sprintf("%v", b)
	if av != bv {
		E("not equal error", a, b)
	}
}

func f4eq(v1, v2, eps float32) bool {
	if v1 == v2 {
		return true
	}
	diff := math.Abs(float64(v1 - v2))
	maxAbs := math.Max(math.Abs(float64(v1)), math.Abs(float64(v2)))
	return diff < float64(eps)*maxAbs
}

func f8eq(v1, v2, eps float64) bool {
	if v1 == v2 {
		return true
	}
	diff := math.Abs(v1 - v2)
	maxAbs := math.Max(math.Abs(v1), math.Abs(v2))
	return diff < eps*maxAbs
}

//line previous space count
func lpsc(li string) (out int32) {
	for i := 0; i < len(li); i += 1 {
		if li[i] == '\t' {
			out += 1
		}
	}
	return out
}

// string previous fix length
func spf(n i8, ch u1, v s) (out s) {
	ov := []byte{}
	for i := li8(v); i < n; i += 1 {
		ov = append(ov, ch)
	}
	ov = append(ov, U1(v)...)
	return s(ov)
}

// string suffix fix length
func ssf(n i8, ch u1, v s) (out s) {
	ov := []byte{}
	ov = append(ov, U1(v)...)
	for i := li8(v); i < n; i += 1 {
		ov = append(ov, ch)
	}
	return s(ov)
}

var convTradData *convtrad

type convtrad struct {
	T2S map[rune]rune
	S2T map[rune]rune
}

func convtradinit() {
	convTradData = &convtrad{}

	convTradData.T2S = make(map[rune]rune)
	convTradData.S2T = make(map[rune]rune)
	ercnt := 0
	cncu := []rune(cnc)
	tdcu := []rune(tdc)
	if len(cncu) != len(tdcu) {
		panic("错误:简体字与繁体字数量不匹配!")
	}
	for k := range cncu {
		old, bold := convTradData.S2T[cncu[k]]
		if bold {
			if old != tdcu[k] {
				fmt.Println(s([]rune{cncu[k]}) + " 简->繁 " + s([]rune{old}) + "!=" + s([]rune{tdcu[k]}))
				ercnt += 1
				continue
			}
		}
		convTradData.S2T[cncu[k]] = tdcu[k]
	}

	for k := range tdcu {
		old, bold := convTradData.T2S[tdcu[k]]
		if bold {
			if old != cncu[k] {
				fmt.Println(s([]rune{tdcu[k]}) + " 繁->简 " + s([]rune{old}) + "!=" + s([]rune{cncu[k]}))
				ercnt += 1
				continue
			}
		}
		convTradData.T2S[tdcu[k]] = cncu[k]
	}
	//字母转简体
	convTradData.S2T['　'] = ' '
	convTradData.S2T['Ａ'] = 'A'
	convTradData.S2T['Ｂ'] = 'B'
	convTradData.S2T['Ｃ'] = 'C'
	convTradData.S2T['Ｄ'] = 'D'
	convTradData.S2T['Ｅ'] = 'E'
	convTradData.S2T['Ｆ'] = 'F'
	convTradData.S2T['Ｇ'] = 'G'
	convTradData.S2T['Ｈ'] = 'H'
	convTradData.S2T['Ｉ'] = 'I'
	convTradData.S2T['Ｊ'] = 'J'
	convTradData.S2T['Ｋ'] = 'K'
	convTradData.S2T['Ｌ'] = 'L'
	convTradData.S2T['Ｍ'] = 'M'
	convTradData.S2T['Ｎ'] = 'N'
	convTradData.S2T['Ｏ'] = 'O'
	convTradData.S2T['Ｐ'] = 'P'
	convTradData.S2T['Ｑ'] = 'Q'
	convTradData.S2T['Ｒ'] = 'R'
	convTradData.S2T['Ｓ'] = 'S'
	convTradData.S2T['Ｔ'] = 'T'
	convTradData.S2T['Ｕ'] = 'U'
	convTradData.S2T['Ｖ'] = 'V'
	convTradData.S2T['Ｗ'] = 'W'
	convTradData.S2T['Ｘ'] = 'X'
	convTradData.S2T['Ｙ'] = 'Y'
	convTradData.S2T['Ｚ'] = 'Z'
	convTradData.S2T['ａ'] = 'a'
	convTradData.S2T['ｂ'] = 'b'
	convTradData.S2T['ｃ'] = 'c'
	convTradData.S2T['ｄ'] = 'd'
	convTradData.S2T['ｅ'] = 'e'
	convTradData.S2T['ｆ'] = 'f'
	convTradData.S2T['ｇ'] = 'g'
	convTradData.S2T['ｈ'] = 'h'
	convTradData.S2T['ｉ'] = 'i'
	convTradData.S2T['ｊ'] = 'j'
	convTradData.S2T['ｋ'] = 'k'
	convTradData.S2T['ｌ'] = 'l'
	convTradData.S2T['ｍ'] = 'm'
	convTradData.S2T['ｎ'] = 'n'
	convTradData.S2T['ｏ'] = 'o'
	convTradData.S2T['ｐ'] = 'p'
	convTradData.S2T['ｑ'] = 'q'
	convTradData.S2T['ｒ'] = 'r'
	convTradData.S2T['ｓ'] = 's'
	convTradData.S2T['ｔ'] = 't'
	convTradData.S2T['ｕ'] = 'u'
	convTradData.S2T['ｖ'] = 'v'
	convTradData.S2T['ｗ'] = 'w'
	convTradData.S2T['ｘ'] = 'x'
	convTradData.S2T['ｙ'] = 'y'
	convTradData.S2T['ｚ'] = 'z'
	//多简体字同繁体
	convTradData.S2T['馀'] = '餘'
	convTradData.S2T['讬'] = '託'
	//多繁体字同简体
	convTradData.T2S['馀'] = '余'
	convTradData.T2S['偽'] = '伪'
	convTradData.T2S['鴈'] = '雁'
	convTradData.T2S['髮'] = '发'
	convTradData.T2S['闇'] = '暗'
	convTradData.T2S['閑'] = '闲'
	convTradData.T2S['髙'] = '闲'
	convTradData.T2S['鹵'] = '卤'
	convTradData.T2S['煕'] = '熙'
	convTradData.T2S['怱'] = '匆'
	convTradData.T2S['黙'] = '默'
	//日本字转中国字, 可能是外国OCR逻辑错误
	convTradData.T2S['査'] = '查'
	convTradData.T2S['巿'] = '市'
	convTradData.T2S['苿'] = '茉'
	convTradData.T2S['伱'] = '你'

	//简体繁体都有的字: 苎-繁体>苧-繁体>薴
	convTradData.T2S['薴'] = '苎'
	convTradData.T2S['昇'] = '升'
	convTradData.T2S['捱'] = '挨'
	convTradData.T2S['孃'] = '娘'
	//不知道哪里的像中文标点符号
	convTradData.T2S['﹐'] = ','
	convTradData.T2S['﹑'] = ','
	convTradData.T2S['﹒'] = '.'
	convTradData.T2S['﹔'] = ','
	convTradData.T2S['﹖'] = '?'
	convTradData.T2S['﹗'] = '!'
	convTradData.T2S['﹙'] = '('
	convTradData.T2S['﹚'] = ')'
	convTradData.T2S['﹛'] = '{'
	convTradData.T2S['﹜'] = '}'
	convTradData.T2S['﹝'] = '['
	convTradData.T2S['﹞'] = ']'
	convTradData.T2S['﹞'] = ']'
	convTradData.T2S['﹟'] = '#'
	convTradData.T2S['﹠'] = '&'
	convTradData.T2S['﹡'] = '*'
	convTradData.T2S['﹢'] = '+'
	convTradData.T2S['﹣'] = '-'
	convTradData.T2S['﹤'] = '<'
	convTradData.T2S['﹥'] = '>'
	convTradData.T2S['﹦'] = '='
	convTradData.T2S['﹨'] = '\\'
	convTradData.T2S['﹩'] = '$'
	convTradData.T2S['﹪'] = '%'
	convTradData.T2S['﹫'] = '@'
	convTradData.T2S['∶'] = ':'
	//中文的
	convTradData.T2S['›'] = '>'
	convTradData.T2S['∕'] = '/'
	convTradData.T2S['─'] = '-'
	convTradData.T2S['│'] = '|'
	convTradData.T2S['、'] = ','
	//convTradData.T2S['。'] = '.'
	convTradData.T2S['！'] = '!'
	convTradData.T2S['＂'] = '"'
	convTradData.T2S['％'] = '%'
	convTradData.T2S['＆'] = '&'
	convTradData.T2S['（'] = '('
	convTradData.T2S['）'] = ')'
	convTradData.T2S['＋'] = '+'
	convTradData.T2S['，'] = ','
	convTradData.T2S['－'] = '-'
	convTradData.T2S['．'] = '.'
	convTradData.T2S['／'] = '/'
	convTradData.T2S['：'] = ':'
	convTradData.T2S['；'] = ';'
	convTradData.T2S['＜'] = '<'
	convTradData.T2S['＞'] = '>'
	convTradData.T2S['？'] = '?'
	convTradData.T2S['［'] = '['
	convTradData.T2S['］'] = ']'
	convTradData.T2S['］'] = ']'
	convTradData.T2S['｛'] = '{'
	convTradData.T2S['｜'] = '|'
	convTradData.T2S['｝'] = '}'
	convTradData.T2S['～'] = '~'
	convTradData.T2S['箇'] = '个'
	convTradData.T2S['麽'] = '么'
	convTradData.T2S['鈡'] = '钟'
	convTradData.T2S['鼈'] = '鳖'
	convTradData.T2S['ɡ'] = 'g'
	convTradData.T2S['甁'] = '瓶'
	convTradData.T2S['○'] = '〇'
	convTradData.T2S['幷'] = '并'
	convTradData.T2S['俆'] = '徐'
	convTradData.T2S['尙'] = '尚'
	convTradData.T2S['摺'] = '折'
	convTradData.T2S['貹'] = '胜'
	convTradData.T2S['唸'] = '念'
	convTradData.T2S['硏'] = '研'
	convTradData.T2S['寑'] = '寝'
	convTradData.T2S['劵'] = '券'
	convTradData.T2S['沬'] = '沫'
	convTradData.T2S['臝'] = '赢'
	convTradData.T2S['淸'] = '清'
	convTradData.T2S['墻'] = '墙'
	convTradData.T2S['豋'] = '登'
	convTradData.T2S['敎'] = '教'
	convTradData.T2S['銹'] = '锈'
	convTradData.T2S['拚'] = '拼'
	convTradData.T2S['锺'] = '钟'
	convTradData.T2S['薨'] = '死'
	convTradData.T2S['拚'] = '拼'
	convTradData.T2S['曆'] = '历'
	convTradData.T2S['焏'] = '急'
	convTradData.T2S['谘'] = '咨'
	convTradData.T2S['囯'] = '国'
	convTradData.T2S['岀'] = '出'
	convTradData.T2S['讬'] = '托'
	convTradData.T2S['垻'] = '坝'
	convTradData.T2S['簽'] = '签'
	convTradData.T2S['鳯'] = '凤'
	convTradData.T2S['註'] = '注'
	convTradData.T2S['寳'] = '宝'
	convTradData.T2S['椐'] = '据'
	convTradData.T2S['崐'] = '昆'
	convTradData.T2S['镢'] = '昆'
	convTradData.T2S['靑'] = '青'
	convTradData.T2S['旳'] = '的'
	convTradData.T2S['妺'] = '妹'
	convTradData.T2S['濛'] = '蒙'
	convTradData.T2S['姦'] = '奸'
	convTradData.T2S['盃'] = '杯'
	//OCR 识别错误的字纠正
	convTradData.T2S['奷'] = '奸'
	convTradData.T2S['徏'] = '徒'
	convTradData.T2S['幵'] = '开'
	convTradData.T2S['逬'] = '进'
	convTradData.T2S['杮'] = '柿'
	convTradData.T2S['彊'] = '疆'
	convTradData.T2S['袓'] = '祖'
	convTradData.T2S['抺'] = '抹'
	convTradData.T2S['愓'] = '惕'
	convTradData.T2S['嘠'] = '嘎'
	convTradData.T2S['苺'] = '莓'
	convTradData.T2S['吿'] = '告'
	convTradData.T2S['祼'] = '裸'
	if ercnt > 0 {
		panic("错误数量:" + Is(ercnt))
	}
}

// ToSimp converts string from Traditional Chinese to Simplified Chinese.
func tosimp(src any) string {
	switch v := src.(type) {
	case string:
		r := []rune(v)
		for k := range r {
			_, exists := convTradData.T2S[r[k]]
			if exists {
				r[k] = convTradData.T2S[r[k]]
			}
		}
		return string(r)
	case []byte:
		r := []rune(s(v))
		for k := range r {
			_, exists := convTradData.T2S[r[k]]
			if exists {
				r[k] = convTradData.T2S[r[k]]
			}
		}
		return string(r)
	default:
		E("type error", tn(src), src)
	}
	return ""
}

// ToTrad converts string from Simplified Chinese to Traditional Chinese.
func totrad(src any) string {
	switch v := src.(type) {
	case string:
		r := []rune(v)
		for k := range r {
			_, exists := convTradData.S2T[r[k]]
			if exists {
				r[k] = convTradData.S2T[r[k]]
			}
		}
		return string(r)
	case []byte:
		r := []rune(s(v))
		for k := range r {
			_, exists := convTradData.S2T[r[k]]
			if exists {
				r[k] = convTradData.S2T[r[k]]
			}
		}
		return string(r)
	default:
		E("type error", tn(src), src)
	}
	return ""
}

var 国家名字 = []string{"不丹", "东帝汶", "中国", "中非共和国", "丹麦", "乌克兰", "乌兹别克斯坦", "乌干达", "乌拉圭", "乍得", "也门", "亚美尼亚", "以色列", "伊拉克", "伊朗伊斯兰共和国", "伯利兹", "佛得角", "俄罗斯联邦", "保加利亚", "克罗地亚", "冈比亚", "冰岛", "几内亚", "几内亚比绍", "列支敦士登", "刚果民主共和国", "刚果（布）", "利比亚", "利比里亚", "加拿大", "加纳", "加蓬", "匈牙利", "北马其顿", "南苏丹", "南非", "博茨瓦纳", "卡塔尔", "卢旺达", "卢森堡", "印度", "印度尼西亚", "危地马拉", "厄瓜多尔", "厄立特里亚", "古巴", "吉尔吉斯斯坦", "吉布提", "哈萨克斯坦", "哥伦比亚", "哥斯达黎加", "喀麦隆", "图瓦卢", "土库曼斯坦", "土耳其", "圣卢西亚", "圣基茨和尼维斯", "圣多美和普林西比", "圣文森特和格林纳丁斯", "圣马力诺", "圭亚那", "坦桑尼亚联合共和国", "埃及", "埃塞俄比亚", "基里巴斯", "塔吉克斯坦", "塞内加尔", "塞尔维亚", "塞拉利昂", "塞浦路斯", "塞舌尔", "墨西哥", "多哥", "多民族玻利维亚国", "多米尼克", "多米尼加共和国", "大不列颠及北爱尔兰联合王国", "大韩民国", "奥地利", "委内瑞拉玻利瓦尔共和国", "孟加拉国", "安哥拉", "安提瓜和巴布达", "安道尔", "密克罗尼西亚联邦", "尼加拉瓜", "尼日利亚", "尼日尔", "尼泊尔", "巴勒斯坦", "巴哈马", "巴基斯坦", "巴巴多斯", "巴布亚新几内亚", "巴拉圭", "巴拿马", "巴林", "巴西", "布基纳法索", "布隆迪", "希腊", "帕劳", "德国", "意大利", "所罗门群岛", "拉脱维亚", "挪威", "捷克", "摩尔多瓦共和国", "摩洛哥", "摩纳哥", "文莱达鲁萨兰国", "斐济", "斯威士兰", "斯洛伐克", "斯洛文尼亚", "斯里兰卡", "新加坡", "新西兰", "日本", "智利", "朝鲜民主主义人民共和国", "柬埔寨", "格林纳达", "格鲁吉亚", "梵蒂冈", "比利时", "毛里塔尼亚", "毛里求斯", "汤加", "沙特阿拉伯", "法国", "波兰", "波斯尼亚和黑塞哥维那", "泰国", "津巴布韦", "洪都拉斯", "海地", "澳大利亚", "爱尔兰", "爱沙尼亚", "牙买加", "特立尼达和多巴哥", "瑙鲁", "瑞典", "瑞士", "瓦努阿图", "白俄罗斯", "科威特", "科摩罗", "科特迪瓦", "秘鲁", "突尼斯", "立陶宛", "索马里", "约旦", "纳米比亚", "缅甸", "罗马尼亚", "美利坚合众国", "老挝人民民主共和国", "肯尼亚", "芬兰", "苏丹", "苏里南", "荷兰王国", "莫桑比克", "莱索托", "菲律宾", "萨尔瓦多", "萨摩亚", "葡萄牙", "蒙古", "西班牙", "贝宁", "赞比亚", "赤道几内亚", "越南", "阿塞拜疆", "阿富汗", "阿尔及利亚", "阿尔巴尼亚", "阿拉伯叙利亚共和国", "阿拉伯联合酋长国", "阿曼", "阿根廷", "马尔代夫", "马拉维", "马来西亚", "马绍尔群岛", "马耳他", "马达加斯加", "马里", "黎巴嫩", "黑山"}
var entnadrs = enptrs + " \r\n\t" //english text no alpha digit regex string
var utf8bom = 0xefbbbf
var uagent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:135.0) Gecko/20100101 Firefox/135.0"
var cnzyf = `abcdefghijklmnopqrstuwxyzàáèéìíòóùúüāēěīōūǎǐǒǔǘǚǜ`
var enp4r string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,./ \t\r\n"      //english punct for regex
var enptodot4r string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,/' \t\r\n" //punct for regex
var upc = `!-~¡-¬®-ʸʻ-ˁːˑˠ-ˤˮͰ-ͳͶͷͺ-;Ά-ΊΌΎ-ΡΣ-ϵϷ-ҁҊ-ԣԱ-Ֆՙ-՟ա-և։֊־׀׃׆א-תװ-״؉؊،؍؛؞؟ء-ي٠-ٯٱ-ەۥۦۮ-ۼۿ-܍ܐܒ-ܯݍ-ޥޱ߀-ߪߴߵ߷-ߺऄ-हऽॐक़-ॡ।-ॲॻ-ॿঅ-ঌএঐও-নপ-রলশ-হঽৎড়ঢ়য়-ৡ০-ৱਅ-ਊਏਐਓ-ਨਪ-ਰਲਲ਼ਵਸ਼ਸਹਖ਼-ੜਫ਼੦-੯ੲ-ੴઅ-ઍએ-ઑઓ-નપ-રલળવ-હઽૐૠૡ૦-૯ଅ-ଌଏଐଓ-ନପ-ରଲଳଵ-ହଽଡ଼ଢ଼ୟ-ୡ୦-୯ୱஃஅ-ஊஎ-ஐஒ-கஙசஜஞடணதந-பம-ஹௐ௦-௯అ-ఌఎ-ఐఒ-నప-ళవ-హఽౘౙౠౡ౦-౯ಅ-ಌಎ-ಐಒ-ನಪ-ಳವ-ಹಽೞೠೡ೦-೯അ-ഌഎ-ഐഒ-നപ-ഹഽൠൡ൦-൯ൺ-ൿඅ-ඖක-නඳ-රලව-ෆ෴ก-ฺเ-๛ກຂຄງຈຊຍດ-ທນ-ຟມ-ຣລວສຫອ-ະາຳຽເ-ໄໆ໐-໙ໜໝༀ༄-༒༠-༩༺-༽ཀ-ཇཉ-ཬ྅ྈ-ྋ࿐-࿔က-ဪဿ-ၕၚ-ၝၡၥၦၮ-ၰၵ-ႁႎ႐-႙Ⴀ-Ⴥა-ჼᄀ-ᅙᅟ-ᆢᆨ-ᇹሀ-ቈቊ-ቍቐ-ቖቘቚ-ቝበ-ኈኊ-ኍነ-ኰኲ-ኵኸ-ኾዀዂ-ዅወ-ዖዘ-ጐጒ-ጕጘ-ፚ፡-፨ᎀ-ᎏᎠ-Ᏼᐁ-ᙶᚁ-᚜ᚠ-ᛰᜀ-ᜌᜎ-ᜑᜠ-ᜱ᜵᜶ᝀ-ᝑᝠ-ᝬᝮ-ᝰក-ឳ។-៚ៜ០-៩᠀-᠊᠐-᠙ᠠ-ᡷᢀ-ᢨᢪᤀ-ᤜ᥄-ᥭᥰ-ᥴᦀ-ᦩᧁ-ᧇ᧐-᧙᧞᧟ᨀ-ᨖ᨞᨟ᬅ-ᬳᭅ-ᭋ᭐-᭠ᮃ-ᮠᮮ-᮹ᰀ-ᰣ᰻-᱉ᱍ-᱿ᴀ-ᶿḀ-ἕἘ-Ἕἠ-ὅὈ-Ὅὐ-ὗὙὛὝὟ-ώᾀ-ᾴᾶ-ᾼιῂ-ῄῆ-ῌῐ-ΐῖ-Ίῠ-Ῥῲ-ῴῶ-ῼ‐-…‰-⁃⁅-⁑⁓-⁞ⁱ⁽-ⁿ₍₎ₐ-ₔℂℇℊ-ℓℕℙ-ℝℤΩℨK-ℭℯ-ℹℼ-ℿⅅ-ⅉⅎⅠ-ↈ〈〉❨-❵⟅⟆⟦-⟯⦃-⦘⧘-⧛⧼⧽Ⰰ-Ⱞⰰ-ⱞⱠ-Ɐⱱ-ⱽⲀ-ⳤ⳹-⳼⳾-ⴥⴰ-ⵥⵯⶀ-ⶖⶠ-ⶦⶨ-ⶮⶰ-ⶶⶸ-ⶾⷀ-ⷆⷈ-ⷎⷐ-ⷖⷘ-ⷞ⸀-⸮⸰、-〃々-】〔-〟〡-〩〰-〵〸-〽ぁ-ゖゝ-ヿㄅ-ㄭㄱ-ㆎㆠ-ㆷㇰ-ㇿ㐀-䶵一-鿃ꀀ-ꒌꔀ-ꘫꙀ-ꙟꙢ-ꙮ꙳꙾Ꚁ-ꚗꜢ-ꞇꞋꞌꟻ-ꠁꠃ-ꠅꠇ-ꠊꠌ-ꠢꡀ-꡷ꢂ-ꢳ꣎-꣙꤀-ꤥ꤮-ꥆ꥟ꨀ-ꨨꩀ-ꩂꩄ-ꩋ꩐-꩙꩜-꩟가-힣豈-鶴侮-頻並-龎ﬀ-ﬆﬓ-ﬗיִײַ-ﬨשׁ-זּטּ-לּמּנּסּףּפּצּ-ﮱﯓ-﴿ﵐ-ﶏﶒ-ﷇﷰ-ﷻ︐-︙ ︰-﹒﹔-﹡﹣﹨﹪﹫ﹰ-ﹴﹶ-ﻼ！-＃％-＊，-；？-］＿ａ-｛｝｟-ﾾￂ-ￇￊ-ￏￒ-ￗￚ-ￜ`
var dmr = regexp.MustCompile("^[0-9]$")
var cnc string = "〇㐷㑇㑈㑩㔉㖊㖞㙍㤽㥪㧏㧑㧟㧰㭎㭏㮾㱩㱮㲿㳔㳕㳠㴋㶶㻅䁖䃅䃟䅉䅟䇲䉤䌷䌹䌽䍀䍁䓓䓕䓖䓨䓬䗖䗛䜣䝙䞍䞐䥺䦃䦅䦆䦶䦷䱵䲗䲟䲠䲢䳍䴓䴔䴕䴖䴗䴘䴙䶮一丁七万丈三上下不与丏丐丑专且丕世丘丙业丛东丝丞丢两严丧个丫中丰串临丸丹为主丽举乃久么义之乌乍乎乏乐乒乓乔乖乘乙乜九乞也习乡书乩乪买乱乳乾亀了予争事二于亏云互五井亘亚些亜亟亡亢交亥亦产亨亩享京亭亮亲亳亵亶亸亹人亿什仁仃仄仅仆仇仉今介仌仍从仑仓仔仕他仗付仙仚仞仟仡代令以仨仪仫们仰仲仵件价任份仿企伃伈伉伊伍伎伏伐休众优伙会伛伝伞伟传伡伢伣伤伥伦伧伪伫伯估伴伶伸伺似伽伾佃但位低住佐佑体何佗佘余佚佛作佝佞佟你佣佤佧佩佬佯佰佳佴佶佷佺佻佼使侃侄侈侉例侍侎侏侑侗供依侠侣侥侦侧侨侩侪侬侭侮侯侵侹便促俄俊俎俏俐俑俗俘俚保俞俟信俣俦俨俩俪俫俭修俯俱俳俵俶俸俺俾倌倍倏倒倓倔倘候倚倜借倡倥倦倨倩倪倬倭倮倴债值倾偃假偈偌偎偏偕做停健偬偶偷偹偻偾偿傀傅傈傍傕傣傤傥傧储傩催傲傻像僖僚僦僧僬僮僰僳僵僻儆儋儒儡儿兀允元兄充兆先光克免児兑兔兕兖党兜兢入全八公六兮兰共关兴兵其具典兹养兼兽兿冀冁冄内冇冈冉册再冏冒冕冗写冚军农冠冢冤冥冧冨冬冮冯冰冲决冴况冶冷冻冼冽净凃凄准凇凉凋凌减凑凖凛凝几凡凤凪凫凭凯凰凳凶凸凹出击凼函凿刀刁刃分切刈刊刍刎刑划刓刕刖列刘则刚创初删判刨利别刬刭刮到制刷券刹刺刻刽刿剀剁剂剃剅削剌前剐剑剔剖剜剡剥剧剩剪副割剽剿劂劈力劝办功加务劢劣劦动助努劫劬劭励劲劳劼劾势勃勇勉勋勍勐勒勖勘勚募勤勺勾勿匀包匆匈匋匍匐匕化北匙匝匠匡匣匦匪匮匹区医匼匾匿十千卅升午卉半卍华协卐卑卒卓单卖南博卜卞卟占卡卢卣卤卦卧卫卮卯印危即却卵卷卸卺卿厂厄厅历厉压厌厍厐厔厕厘厚厝原厢厣厥厦厨厩厮厹去县叁参叆叇又叉及友双反发叒叔叕取受变叙叛叟叠口古句另叨叩只叫召叭叮可台叱史右叵叶号司叹叼叽吁吃各吆合吉吊吋同名后吏吐向吓吕吖吗君吝吞吟吠吡吥否吧吨吩含听吭吮启吱吲吴吵吸吹吻吼吽吾呀呃呆呇呈告呋呎呐呒呓呕呖呗员呙呛呜呢呣呤呦周呫呯呱呲味呵呷呸呻呼命咀咁咂咄咆咇咋和咎咏咐咒咔咕咖咘咙咚咛咜咝咡咣咤咦咧咨咩咪咫咬咯咱咳咴咸咻咽咾咿哀品哄哆哇哈哉哋哌响哎哏哐哑哒哓哔哕哗哙哚哜哝哞哟哥哦哧哨哩哪哭哮哱哲哺哼哽唁唆唇唉唏唐唑唔唛唝唠唡唢唤唧唬售唯唰唱唳唵唷唼唾唿啁啃啄商啉啊啐啕啖啜啡啤啥啦啧啪啬啭啮啯啰啴啵啶啷啸啻啼啾喀喂喃善喆喇喉喊喋喏喑喔喘喙喜喝喟喣喤喧喱喳喵喷喹喻喽喾嗄嗅嗉嗌嗍嗐嗑嗒嗓嗔嗖嗜嗝嗞嗟嗡嗣嗤嗥嗦嗨嗪嗫嗬嗯嗲嗳嗵嗷嗽嘀嘁嘈嘉嘌嘎嘏嘕嘘嘚嘛嘞嘟嘡嘢嘣嘤嘧嘬嘱嘲嘴嘶嘹嘻嘿噇噉噌噎噔噗噘噜噢噤器噩噪噫噬噱噶噻噼嚅嚎嚏嚒嚓嚣嚬嚯嚷嚼囊囍囔囚四囜回囟因囡团団囤囧囫园困囱围囵囷囹固国图囿圃圄圆圈圉圊圌圐圙圜土圣在圩圪圭圯地圳圹场圻圾址坂均坉坊坌坍坎坏坐坑坔块坚坛坜坝坞坟坠坡坤坦坨坩坪坫坬坭坯坳坵坷坻坼坽垂垃垄垅垆垇垈型垌垒垓垕垙垚垛垞垟垠垡垢垣垤垦垧垩垫垭垮垯垱垲垴垵垸垾埂埃埇埋埌城埏埒埔埕埗埘埙埚埜埝域埠埤埪埫埭埯埲埸培基埼埽堂堆堇堋堌堍堎堑堕堙堞堠堡堤堨堪堮堰堵堺堼堽塄塅塆塈塌塍塑塔塘塝塞塥填塬塭塱塾墀墁境墅墉墒墓墕墘墙增墟墡墨墩墫墱壁壄壅壆壑壕壤士壬壮声壱壳壶壸壹处备复夏夔夕外夙多夜够大天太夫夬夭央夯失头夷夸夹夺夻夼夿奁奂奄奇奈奉奋奎奏契奓奔奕奖套奘奚奠奡奢奤奥女奴奶奸她好如妃妄妆妇妈妊妍妒妓妖妗妘妙妞妟妣妤妥妨妩妪妫妮妯妲妸妹妻妾姆姊始姐姑姒姓委姗姘姚姜姝姣姥姨姫姬姱姵姹姻姽姿威娃娄娅娆娇娈娉娌娑娓娘娜娟娠娣娥娩娱娲娴娶娼婀婆婉婊婍婕婚婠婢婧婪婳婴婵婶婷婺婿媒媚媛媪媭媲媳媸媾嫁嫂嫉嫌嫒嫔嫖嫘嫚嫡嫣嫦嫩嫫嫱嬉嬖嬗嬛嬬嬴嬷嬿孀子孑孓孔孕孖字存孙孚孛孜孝孟孢季孤学孨孩孪孬孮孰孱孳孵孺孽宁它宅宇守安宋完宏宒宓宕宗官宙定宛宜宝实実宠审客宣室宥宦宪宫宰害宴宵家宸容宽宾宿寂寄寅密寇富寐寒寓寝寞察寡寥寨寮寯寰寸对寺寻导対寿封射尅将尉尊小少尓尔尕尖尘尚尛尜尝尠尤尥尧尪尬就尴尸尹尺尻尼尽尾尿局屁层屃居屈屉届屋屌屎屏屐屑展属屠屡屣履屦屮屯山屲屳屹屺屾屿岁岂岈岊岌岍岎岏岐岑岔岕岖岗岘岙岚岛岜岝岞岠岢岣岧岩岫岬岭岱岳岵岷岸岽岿峁峃峄峇峋峎峑峒峙峛峡峣峤峥峦峧峨峩峪峭峰峻峿崀崁崂崃崄崆崇崎崔崖崛崞崟崤崦崧崩崭崮崴崽崾嵇嵊嵋嵌嵎嵖嵘嵚嵛嵝嵩嵫嵬嵯嵴嶀嶂嶍嶓嶙嶝嶲嶷嶾巅巉巌巍巛川州巡巢工左巧巨巩巫差巯己已巳巴巷巺巽巾帀币市布帅帆师希帏帐帕帖帘帙帚帛帜帝带帧席帮帱帷常帻帼帽幂幄幅幌幔幕幛幞幡幢干平年并幸幺幻幼幽广庀広庄庆庇床庋序庐庑庒库应底庖店庙庚府庞废庠庥度座庪庭庵庶康庸庼庾廉廊廒廓廖廘廙廪廮延廷建廻廿开弁异弃弄弇弈弊弋弎式弑弓引弗弘弛弟张弥弦弧弩弪弭弯弱弶弹强弼彀归当录彖彗彘彚彝彟形彣彤彦彧彨彩彪彬彭彰影彷役彻彼往征徂径待徇很徉徊律徐徒徕得徘徙徜御徥徨循徬徭微徳德徽心必忆忌忍忏忐忑忒忖志忘忙忝忠忡忤忧忪快忱念忸忻忽忾忿怀态怂怃怄怅怆怎怏怒怔怕怖怙怜思怠怡急怦性怨怩怪怯怵总怼怿恃恋恍恐恒恕恙恢恣恤恨恩恪恫恬恭息恰恳恵恶恸恹恺恻恼恽恿悃悄悉悌悍悔悖悚悟悠患悦您悪悫悬悭悮悯悰悱悲悴悸悻悼情惆惊惋惑惕惘惚惛惜惟惠惣惦惧惨惩惫惬惭惮惯惰想惴惶惹惺愁愈愉愍愎意愕愚感愠愣愤愦愧愫愳愿慈慌慎慑慕慢慧慨慭慰慵慷憋憎憔憙憧憨憩憬憷憾懂懈懊懋懑懒懔懦懵懿戆戈戊戋戌戍戎戏成我戒戕或戗战戚戛戟戡戢戤戦截戬戮戯戳戴户戸戽戾房所扁扆扇扈扉手才扎扐扑扒打扔托扛扞扣扥扦执扩扪扫扬扭扮扯扰扳扶批扼找承技抄抉把抑抒抓投抖抗折抚抛抟抠抡抢护报抨抪披抬抱抵抹抻押抽抿拂拃拄担拆拇拈拉拊拌拍拎拐拒拓拔拖拗拘拙招拜拟拢拣拥拦拧拨择括拭拮拯拱拳拴拷拻拼拽拾拿持挂指挈按挎挑挓挖挚挛挜挝挞挟挠挡挢挣挤挥挦挨挪挫振挲挹挺挽捂捅捆捉捋捌捍捎捏捐捕捞损捡换捣捧捩捭据捶捷捺捻掀掂掇授掉掌掎掏掐排掖掘掠探掣接控推掩措掬掮掰掳掴掷掸掺掼揄揆揉揍描提插揖揠握揣揩揪揭揲援揶揻揽揾揿搀搁搂搄搅搌搏搐搓搔搜搞搠搡搧搪搬搭搰搴携搽摁摄摅摆摇摈摊摒摔摘摛摞摧摩摭摸摹撂撄撅撇撑撒撕撖撙撞撤撩撬播撮撰撵撷撸撺撼擀擂擅擈操擎擒擘擞擢擤擥擦攀攒攘攥攦攫攮支收攸改攻放政故效敌敏救敕敖教敚敛敝敞敢散敦敩敬敭数敲整敷文斋斌斐斑斓斗料斛斜斟斡斤斥斧斩斫断斯新方施旁旃旅旋旌旎族旖旗无既日旦旧旨早旬旭旮旯旱旴旵时旷旸旺旻旼昀昂昃昄昆昉昊昌明昏易昔昕昙昝星映春昧昨昭是昱昴昵昶昺昼昽显晁晃晅晋晌晏晒晓晔晕晖晗晚晞晟晤晥晦晧晨晬普景晰晳晴晶晷智晾暂暄暅暇暑暖暗暝暧暨暮暴暹暾曈曌曙曚曜曝曦曩曰曱曲曳更曷曹曼曽曾替最朁月有朊朋服朐朔朕朗望朝期朣朦木未末本札术朱朳朴朵朸机朽杀杂权杄杆杈杉杌李杏材村杓杖杜杞束杠条来杧杨杩杪杭杯杰杲杳杵杷杻杼松板极构枇枉枊枋析枕林枚果枝枞枢枣枥枦枧枨枪枫枭枯枰枲枳架枷枸枹柁柃柄柏某柑柒染柔柘柚柜柞柠查柩柬柮柯柱柳柴柽柿栀栃栅栆标栈栉栊栋栌栎栏树栒栓栖栗栘栜栝栟校栢栩株栱栲栳样核根栻格栽栾桀桁桂桃桄桅框案桉桊桌桎桐桑桓桔桕桠桡桢档桤桥桦桧桨桩桪桫桯桲桴桶桷桹梁梂梃梅梆梏梓梗梡梢梣梦梧梨梫梭梯械梳梵梶梼梾梿检棁棂棆棉棋棍棒棓棕棘棚棠棣棨棪棫棬森棯棱棵棺棻棽椀椁椅椋植椎椑椒椝椟椠椢椤椫椭椮椰椴椹椽椿楂楔楗楚楝楞楠楢楣楦楩楪楫楮楯楷楸楹楼楽概榃榄榅榆榇榈榉榎榔榕榛榜榝榧榨榫榭榴榷榻榼榾槁槃槇槊槌槎槐槑様槚槛槟槠槭槲槺槽槿樊樗樟模樨横樯樱樵樽樾橄橇橘橙橛橡橥橦橱橹橼檀檄檎檐檗檞檠檦檨檩檫檬檽櫔欎欠次欢欣欤欧欯欲欺款歃歆歇歉歌歙止正此步武歧歩歪歰歹死歼殁殃殄殆殇殉殊残殍殒殓殖殚殠殡殪殳殴段殷殿毁毂毅毋母每毒毓比毕毖毗毘毙毛毡毫毯毳毵毷毽氅氆氇氉氏氐民氓气氕氖気氘氙氚氛氟氡氢氤氦氧氨氩氪氮氯氰氲水永氹氽氿汀汁求汆汇汈汉汊汐汕汖汗汛汜汝汞江池污汤汧汨汩汪汫汭汰汲汴汶汹汽汾沁沂沃沄沅沆沇沈沉沌沏沐沓沔沘沙沚沛沟没沢沣沤沥沦沧沨沩沪沫沭沮沯沱沲河沶沸油治沼沽沾沿泃泄泅泉泊泌泐泓泔法泖泗泘泙泛泞泠泡波泣泥注泪泫泮泯泰泱泳泵泶泷泸泺泻泼泽泾洁洄洇洈洊洋洌洎洑洒洗洙洚洛洞洣津洧洨洪洫洭洮洱洲洳洵洸洹洺活洼洽派流浃浄浅浆浇浈浉浊测浍济浏浐浑浒浓浔浕浙浚浛浜浞浠浣浦浩浪浬浭浮浯浰浴海浸涂涅消涉涌涎涑涓涔涕涘涙涚涛涝涞涟涠涡涢涣涤润涧涨涩涪涫涮涯液涴涵涸涿淀淄淅淆淇淋淌淑淖淗淘淙淜淝淞淠淡淤淦淫淬淮淯深淳混淹添淼清渊渌渍渎渐渑渔渕渖渗渚渝渠渡渣渤渥温渭港渰渲渴游渺渼湃湄湉湍湎湓湔湖湘湛湜湟湫湮湲湳湴湻湼湾湿溁溃溅溆溇溉溍溏源溘溜溞溟溢溥溧溪溯溱溴溶溷溺溻滁滂滃滆滇滋滍滏滑滓滔滕滗滘滚滞滟滠满滢滤滥滦滧滨滩滪滳滴滹漂漆漈漉漋漏漓演漕漖漠漥漩漪漫漭漯漱漳漴漷漹漼漾潆潇潋潍潘潜潝潞潟潢潦潩潭潮潲潴潸潺潼潾澂澄澈澉澌澍澎澛澜澡澥澧澪澳澴澶澹激濂濉濑濒濞濠濡濮濯瀌瀍瀎瀑瀚瀛瀞瀣瀬瀼灈灊灌灏灞火灭灯灰灴灵灶灸灼灾灿炀炁炅炆炉炊炎炒炔炕炖炘炙炛炜炝炫炬炭炮炯炳炷炸点炻炼炽烁烂烃烈烊烔烘烙烛烜烝烟烤烦烧烨烩烫烬热烯烷烹烺烽焉焊焌焑焓焕焖焗焘焙焚焜焦焯焰焱然煅煊煌煎煜煞煤煦照煨煮煲煳煴煸煺煽熀熄熇熊熏熔熘熙熛熟熠熥熨熬熳熵熹燃燊燎燔燕燚燥燧燮爀爆爨爪爬爱爵父爷爸爹爻爽爿牁牂片版牌牍牒牙牛牝牟牡牢牤牦牧物牯牲牵特牺牻犀犁犄犆犇犊犋犍犏犒犟犬犯犰犴状犷犸犹狂狄狈狉狍狎狐狒狗狙狝狞狠狡狩独狭狮狯狰狱狲狳狴狷狸狺狻狼猁猃猄猇猊猎猓猕猖猗猛猜猝猞猡猢猥猩猪猫猬献猯猱猴猷猾猿獂獉獐獒獕獗獠獬獭獴獾玄率玉王玎玑玓玕玖玘玙玚玛玟玡玢玥玩玫玭玮环现玱玲玳玷玹玺玻珀珂珅珈珉珊珍珏珐珑珙珞珠珣珥珧珩珪班珰珲珵珸珺珽球琅理琇琉琊琍琎琏琐琚琛琢琥琦琨琪琬琮琯琰琳琴琵琶琼瑁瑄瑕瑗瑙瑚瑛瑜瑞瑟瑢瑭瑮瑰瑶瑷瑸瑾璀璃璆璇璈璋璎璐璘璜璞璟璠璧璨璩璪瓒瓜瓠瓢瓣瓤瓦瓮瓯瓴瓶瓷瓿甄甍甑甗甘甙甚甜生甡甥用甩甪甫甬甭田由甲申甴电甶男甸町画甽甾畅畈畊畋界畎畏畔畖留畚畛畜畤略畦番畬畲畴畸畹畽畾畿疁疃疆疍疏疑疔疖疗疙疚疝疟疠疡疣疤疥疫疬疭疮疯疱疲疳疴疵疸疹疼疽疾痂痄病症痈痉痊痍痒痔痕痖痘痛痞痢痣痤痦痧痨痪痫痰痱痲痳痴痹痼痿瘀瘁瘅瘆瘊瘌瘐瘗瘘瘙瘟瘠瘢瘤瘦瘩瘪瘫瘰瘳瘴瘸瘾瘿癀癌癔癖癜癞癣癫癯癸登白百癿皂的皆皇皈皋皎皑皓皕皖皙皛皤皮皱皲皴皿盂盅盆盈益盍盎盏盐监盒盔盖盗盘盛盟盥盦盩盭目盯盱盲直相盹盼盾省眄眇眈眉看眍眙真眠眣眦眨眩眬眭眯眴眵眶眷眸眺眼着睁睇睐睑睚睛睡睢督睥睦睨睫睬睹睽睾睿瞀瞄瞅瞆瞋瞌瞎瞑瞒瞟瞠瞥瞧瞩瞪瞫瞬瞭瞰瞳瞵瞻瞽瞿矍矗矛矜矞矢矣知矩矫矬短矮石矴矶矸矽矾矿砀码砂砌砍砑砒研砖砗砚砜砝砟砠砢砣砥砦砧砩砫砬砭砰砳破砵砷砸砹砺砻砼砾础硁硅硇硋硌硍硎硐硒硕硖硗硙硚硝硠硣硪硫硬硭确硵硷硼硿碁碇碉碌碍碎碑碓碔碗碘碚碛碜碟碡碣碥碧碰碱碲碳碴碶碾磁磅磉磊磋磏磐磕磙磛磜磡磨磬磲磴磷磹磺磻礁礅礓礞礤礳礴示礼礽社祀祁祂祃祈祉祊祋祎祓祖祗祚祛祜祝神祟祠祢祤祥票祭祯祷祸祹祺禀禁禄禅禇福禚禛禧禹禺离禽禾秀私秃秆秉秋种科秒秕秘租秣秤秦秧秩秫秭积称秸秺移秽秾稀稃稊程稍税稔稗稚稞稠稣稲稳稷稹稻稼稽稿穂穆穋穑穗穞穰穴究穷穹空穽穿突窃窄窈窊窍窎窑窒窕窖窗窘窜窝窟窠窣窥窦窨窭窰窳窸窿竂立竑竖站竜竞竟章竣童竦竭端竴竷竹竺竽竿笃笆笈笊笋笏笑笔笕笙笛笞笠笢笤符笨笪笫第笮笹笺笼笾等筋筌筏筐筑筒答策筚筛筜筝筠筮筱筲筵筷筸筹筻筼签筿简箅箍箐箓箔箕箖算箜管箣箦箧箨箩箪箫箬箭箱箴箸篁篆篇篌篑篒篓篙篛篝篡篥篦篮篯篱篷篼篾簇簌簏簕簖簧簪簰簸簿籁籍籰米籴类籼籽粉粑粒粕粗粘粜粝粞粟粤粥粦粨粪粬粮粱粲粳粹粼粽精糁糅糇糊糌糍糕糖糗糙糜糟糠糥糨糯系紊素索紧紫累絫絮絷綦縆縻繁繇繖繙纂纠纡红纣纤纥约级纨纩纪纫纬纭纮纯纰纱纲纳纴纵纶纷纸纹纺纻纼纽纾线绀绁绂练组绅细织终绉绊绋绌绍绎经绐绑绒结绔绕绖绗绘给绚绛络绝绞统绠绡绢绣绤绥绦继绨绩绪绫续绮绯绰绱绲绳维绵绶绷绸绹绺绻综绽绾绿缀缁缂缃缄缅缆缇缈缉缊缋缌缍缎缏缑缒缓缔缕编缗缘缙缚缛缜缝缞缟缠缡缢缣缤缥缦缧缨缩缪缫缬缭缮缯缰缱缲缳缴缵缶缸缺罂罄罐网罔罕罗罘罚罟罡罢罨罩罪置署罳罴罹罻罾羁羊羌美羔羚羞羟羡群羧羫羯羰羲羸羹羼羽羿翀翁翃翅翊翌翎翔翕翘翙翚翟翠翡翥翦翩翰翱翳翻翼耀老考耄者耆耈耋而耍耐耒耔耕耗耘耙耠耢耦耧耨耩耪耳耵耶耷耸耻耽耿聂聃聆聊聋职聍聒联聘聚聣聩聪聿肃肄肆肇肉肋肌肏肓肖肘肚肛肜肝肟肠股肢肤肥肩肪肫肮肯肱育肴肷肸肺肼肽肾肿胀胁胂胃胄胆背胍胎胐胖胗胙胚胛胜胝胞胡胤胥胧胨胩胪胫胭胯胰胱胲胳胴胶胸胺胼能脂脆脉脊脍脎脏脐脑脒脓脔脖脘脚脬脯脱脲脶脸脾脿腄腆腈腊腋腌腐腑腓腔腕腘腙腚腥腧腩腭腮腰腱腴腹腺腻腼腽腾腿膀膂膈膊膏膑膘膛膜膝膦膨膳膺膻臀臁臂臃臆臊臌臑臜臣臧自臬臭至致臵臶臻臼臾舀舁舂舅舆舌舍舐舒舔舖舛舜舞舟舢舣舥舨航舫般舰舱舲舵舶舷舸船舻舾艄艇艉艏艘艚艮良艰色艳艴艸艺艽艾艿节芃芈芊芋芍芎芏芐芑芒芔芗芘芙芜芝芟芡芥芦芨芩芪芫芬芭芮芯芰花芳芴芶芷芸芹芽芾芿苁苄苇苈苉苊苋苌苍苎苏苑苒苓苔苕苗苘苛苜苝苞苟苡苣苤若苦苨苫苯英苳苴苷苹苾茀茁茂范茄茅茆茇茈茉茋茌茎茏茐茑茔茕茖茗茚茛茜茡茧茨茫茬茭茯茱茴茵茶茸茹茺茻茼荀荃荄荆荇草荌荏荐荑荒荔荖荘荙荚荛荜荝荞荟荠荡荣荤荥荦荧荨荩荪荫荬荭荮药荳荵荷荸荻荼荽莅莆莉莋莎莒莓莕莘莙莜莞莠莨莩莪莫莰莱莲莳莴莶获莸莹莺莼莽菀菁菅菇菈菉菊菌菍菏菓菔菖菘菜菝菟菠菡菥菧菩菪菫菰菱菲菸菽萁萂萃萄萆萋萌萍萎萏萐萘萚萜萝萤营萦萧萨萩萱萸萹萼落葆葑著葙葚葛葜葡董葩葫葬葭葱葳葵葶葸葺蒀蒂蒇蒈蒉蒋蒌蒎蒏蒗蒙蒜蒡蒨蒯蒲蒴蒸蒹蒺蒽蒾蒿蓁蓂蓄蓇蓉蓊蓍蓐蓑蓓蓖蓝蓟蓠蓢蓣蓥蓦蓨蓬蓼蓿蔂蔃蔈蔌蔍蔑蔓蔗蔚蔟蔡蔫蔬蔴蔵蔷蔸蔹蔺蔻蔼蔽蕃蕄蕈蕉蕊蕌蕗蕙蕤蕨蕫蕰蕲蕴蕹蕺蕾薄薅薇薏薛薜薢薤薪薫薮薯薰薷藁藉藏藐藓藕藜藟藠藤藦藨藩藻藿蘂蘅蘑蘖蘘蘧蘩蘸蘼虎虏虐虑虒虔虚虞虢虫虬虮虱虵虹虺虻虼虽虾虿蚀蚁蚂蚃蚆蚊蚋蚌蚍蚓蚕蚖蚜蚝蚣蚤蚧蚩蚪蚬蚭蚯蚰蚱蚲蚴蚶蚺蛀蛄蛆蛇蛉蛊蛋蛎蛏蛐蛑蛔蛙蛛蛞蛟蛤蛭蛮蛰蛱蛲蛳蛴蛸蛹蛾蜀蜂蜃蜇蜈蜉蜊蜍蜒蜓蜕蜗蜘蜚蜜蜡蜢蜣蜥蜮蜱蜴蜷蜻蜾蜿蝇蝈蝉蝌蝎蝓蝗蝙蝛蝠蝣蝤蝥蝮蝰蝲蝴蝶蝼蝽蝾螀螂螃螅螈螋融螓螟螠螣螨螫螬螭螯螱螲螳螵螺螽蟀蟆蟊蟋蟌蟏蟑蟒蟖蟛蟠蟥蟮蟷蟹蟾蠃蠊蠋蠓蠕蠡蠢蠵蠹血衄衅行衍衔衖街衙衡衢衣补表衩衫衬衮衰衲衷袁袂袄袅袆袈袋袍袒袖袜袢袤袪被袭袯袱袾裁裂装裆裈裎裒裔裕裘裙裟裢裣裤裥裨裰裱裳裴裸裹褂褎褐褒褓褔褙褚褛褡褥褪褴褶襁襄襕襞襟襻西要覃覅覆覌见观觃规觅视觇览觉觊觋觌觍觎觏觐觑角觜觞解觥触觯觻觽言訇訚訾詟詹誉誊誓謇謦警譬计订讣认讥讦讧讨让讪讫训议讯记讱讲讳讴讵讶讷许讹论讻讼讽设访诀证诂诃评诅识诇诈诉诊诋诌词诎诏诐译诒诓诔试诖诗诘诙诚诛诜话诞诟诠诡询诣诤该详诧诨诩诪诫诬语诮误诰诱诲诳说诵诶请诸诹诺读诼诽课诿谀谁谂调谄谅谆谇谈谉谊谋谌谍谎谏谐谑谒谓谔谕谖谗谙谚谛谜谝谞谟谠谡谢谣谤谥谦谧谨谩谪谫谬谭谮谯谰谱谲谳谴谵谶谷豁豆豇豉豊豌豕豚象豢豪豫豮豳豸豹豺貂貅貉貌貎貒貔貘賨贝贞负贠贡财责贤败账货质贩贪贫贬购贮贯贰贱贲贳贴贵贶贷贸费贺贻贼贽贾贿赀赁赂赃资赅赆赇赈赉赊赋赌赍赎赏赐赑赒赓赔赕赖赗赘赙赚赛赜赝赞赟赠赡赢赣赤赦赧赪赫赭走赳赴赵赶起赸趁趄超越趋趔趟趣趱足趴趵趸趺趼趾趿跃跄跆跋跌跎跏跐跑跖跗跚跛距跞跟跤跨跩跪跬路跳践跶跷跸跹跺跻踅踉踊踌踎踏踝踞踟踢踩踪踬踮踯踱踵踹踺踽蹀蹁蹂蹄蹇蹈蹉蹊蹋蹍蹑蹒蹚蹡蹦蹩蹬蹭蹰蹲蹴蹶蹼蹿躁躅躇躏躜身躬躯躲躺车轧轨轩轪轫转轭轮软轰轱轲轳轴轵轶轷轸轹轺轻轼载轾轿辀辁辂较辄辅辆辇辈辉辊辋辌辍辎辏辐辑辒输辔辕辖辗辘辙辚辛辜辞辟辣辨辩辪辫辬辰辱边辺辽达辿迁迂迄迅过迈迎运近迓返还这进远违连迟迢迤迥迦迩迪迫迭迮述迳迷迸迹迺追退送适逃逄逅逆选逊逋逍逎透逐逑递途逖逗通逛逝逞速造逡逢逥逦逮逯逵逶逸逻逼逾遁遂遇遍遏遐遑遒道遗遛遢遣遥遨遭遮遴遵遽避邀邂邃邈邋邑邓邕邗邙邛邝邠邡邢那邦邨邪邬邮邯邰邱邳邴邵邸邹邺邻邽邾郁郃郄郅郇郊郎郏郐郑郓郗郚郛郜郝郞郡郢郤郦郧部郪郫郭郯郴郸都郾郿鄀鄂鄃鄄鄌鄑鄗鄙鄚鄜鄞鄠鄡鄢鄣鄨鄮鄯鄱酂酃酄酆酉酊酋酌配酏酐酒酗酚酜酝酞酡酣酥酦酩酪酬酮酯酰酱酵酶酷酸酹酽酾酿醇醉醋醌醍醐醑醒醘醚醛醝醪醭醮醯醴醺采釉释里重野量金釜釰鉴銮鋆錾鍌鎏鏖鐾鑫钆钇针钉钊钋钌钍钎钏钐钑钒钓钔钕钖钗钘钙钚钛钜钝钞钟钠钡钢钣钤钥钦钧钨钩钪钫钬钭钮钯钰钱钲钳钴钵钶钷钸钹钺钻钼钽钾钿铀铁铂铃铄铅铆铇铈铉铊铋铌铍铎铏铐铑铒铓铔铕铖铗铘铙铚铛铜铝铞铟铠铡铢铣铤铥铦铧铨铩铪铫铬铭铮铯铰铱铲铳铴铵银铷铸铹铺铻铼铽链铿销锁锂锃锄锅锆锇锈锉锊锋锌锍锎锏锐锑锒锓锔锕锖锗锘错锚锛锜锝锞锟锠锡锢锣锤锥锦锧锨锩锪锫锬锭键锯锰锱锲锳锴锵锶锷锸锹锻锼锽锾锿镀镁镂镃镄镅镆镇镈镉镊镋镌镍镎镏镐镑镒镓镔镕镖镗镘镙镚镛镜镝镞镟镠镡镣镤镥镦镧镨镩镪镫镬镭镮镯镰镱镲镳镴镵镶长门闩闪闫闬闭问闯闰闱闲闳间闵闶闷闸闹闺闻闼闽闾闿阀阁阂阃阄阅阆阇阈阉阊阋阌阍阎阏阐阑阒阓阔阕阖阗阘阙阚阛阜队阡阪阮阱防阳阴阵阶阻阿陀陁陂附际陆陇陈陉陋陌降限陑陔陕陛陟陡院除陦陧陨险陪陬陭陲陵陶陷隃隅隆隈隋隍随隐隔隗隘隙障隧隰隶隼隽难雀雁雄雅集雇雉雊雌雍雎雏雒雕雟雠雨雩雪雯雱雳零雷雹雾需霁霄霅霆震霈霉霍霎霏霓霖霛霜霞霡霨霪霭霰露霸霹霾青靓靔靖静靛非靠靡面靥革靬靳靴靶靺靼鞅鞋鞍鞑鞒鞔鞘鞞鞠鞣鞥鞨鞭鞯鞲韦韧韨韩韪韫韬韭韮音韵韶页顶顷顸项顺须顼顽顾顿颀颁颂颃预颅领颇颈颉颊颋颌颍颎颏颐频颒颓颔颕颖颗题颙颚颛颜额颞颟颠颡颢颣颤颥颦颧颿风飏飐飑飒飓飔飕飖飗飘飙飚飞食飨餍餐餮饕饤饥饦饧饨饩饪饫饬饭饮饯饰饱饲饳饴饵饶饷饸饹饺饼饽饾饿馁馂馃馄馅馆馇馈馉馊馋馌馍馎馏馐馑馒馓馔馕首馗香馥馨马驭驮驯驰驱驲驳驴驵驶驷驸驹驺驻驼驽驾驿骀骁骂骃骄骅骆骇骈骉骊骋验骍骎骏骐骑骒骓骔骕骖骗骘骙骚骛骜骝骞骟骠骡骢骣骤骥骦骧骨骭骰骴骶骷骸骹骺骼髀髁髂髃髅髋髌髑髓髗高髤髥髦髫髭髯髹髻鬃鬈鬓鬘鬟鬣鬶鬻鬼魁魂魃魄魅魆魇魉魍魏魑魔魣鮗鮧鮻鯥鰗鱵鱼鱽鱾鱿鲀鲁鲂鲃鲄鲅鲆鲇鲈鲉鲊鲋鲌鲍鲎鲏鲐鲑鲒鲔鲕鲖鲗鲘鲙鲚鲛鲜鲝鲞鲟鲠鲡鲢鲣鲤鲥鲦鲧鲨鲩鲪鲫鲬鲭鲮鲯鲰鲱鲲鲳鲴鲵鲶鲷鲸鲹鲺鲻鲼鲽鲾鲿鳀鳁鳂鳃鳄鳅鳆鳇鳈鳉鳊鳋鳌鳍鳎鳏鳐鳑鳒鳓鳔鳕鳖鳗鳘鳙鳚鳛鳜鳝鳞鳟鳠鳡鳢鳣鳤鵎鵙鵼鶜鷈鸟鸠鸡鸢鸣鸤鸥鸦鸧鸨鸩鸪鸫鸬鸭鸮鸯鸰鸱鸲鸳鸴鸵鸶鸷鸸鸹鸺鸻鸼鸽鸾鸿鹀鹁鹂鹃鹄鹅鹆鹇鹈鹉鹊鹋鹌鹍鹎鹏鹐鹑鹒鹓鹔鹕鹖鹗鹘鹙鹚鹛鹜鹝鹞鹟鹠鹡鹢鹣鹤鹥鹦鹧鹨鹩鹪鹫鹬鹭鹮鹯鹰鹱鹲鹳鹴鹾鹿麂麇麈麋麒麓麝麟麦麸麹麺麻麾黄黉黍黎黏黑黒黔默黛黜黝黟黠黡黢黥黧黩黪黯黾鼋鼌鼍鼎鼐鼓鼙鼟鼠鼢鼬鼯鼱鼷鼹鼻鼾齁齉齐齑齿龀龁龂龃龄龅龆龇龈龉龊龋龌龙龚龛龟鿏鿔郎凉𠆲𠇹𠋆𠛅𠡠𠮶𠮷𠯟𠱞𠳐𠵼𠺗𡐤𡒄𡥧𡶴𡺃𡺄𢆯𢙏𢙐𢙒𢙓𢣴𢫬𢬍𢽾𣃁𣍯𣍰𣏌𣏢𣏴𣐕𣐿𣒻𣗊𣗋𣘴𣚚𣨼𣬠𣬶𣭲𣲗𣲘𣴓𣴣𣶏𣸣𣺼𤇄𤇭𤇹𤈶𤈷𤉎𤊐𤊞𤊻𤋏𤏳𤞤𤟥𤢗𤧛𤨅𤩽𤬪𤭢𤶊𤾀𥆧𥐟𥙿𥩟𥬠𥮾𥻗𥻵𦈉𦈌𦈐𦈑𦈕𦈡𦛨𦝼𦰏𦶟𧈢𧊒𧊕𧏖𧏗𧏡𧑏𧒽𧝝𧟄𧮪𧴖𧴪𧹖𧿹𨀁𨁂𨅬𨉗𨥈𨥤𨦡𨨗𨮁𨰘𨰜𨰿𨱁𨱂𨱃𨱄𨱅𨱇𨱉𨱋𨱌𨱍𨱎𨱏𨱑𨱒𨱓𨱔𨸂𨺙𩇐𩖖𩙥𩙪𩙫𩠌𩧫𩧲𩧺𩨀𩨃𩨈𩭹𩵚𩷓𩷕𩷶𩻸𩽼𩽾𩾃𩾇𩾌𪉈𪉊𪉍𪉑𪎊𪎌𪕨𪖈𪞝𪟝𪠳𪠸𪡀𪡏𪢮𪣻𪥫𪥿𪧘𪨊𪨗𪨶𪩘𪩷𪪞𪫺𪭢𪭧𪭵𪲛𪳍𪶄𪷽𪹳𪺷𪺽𪻐𪻲𪽈𪾔𪾢𫁟𫂆𫃎𫄙𫄛𫄠𫄣𫄤𫄥𫄧𫄨𫄫𫄬𫄰𫄲𫄳𫄴𫄷𫄸𫅗𫇭𫇴𫈵𫉁𫊸𫊻𫋻𫌀𫌇𫍜𫍡𫍣𫍤𫍥𫍦𫍧𫍯𫍱𫍲𫍴𫍷𫍹𫍽𫎆𫎩𫏋𫐄𫐆𫐇𫐈𫐉𫐌𫐎𫐏𫐐𫐑𫐒𫐓𫐕𫐖𫐘𫐙𫐷𫑘𫑡𫑷𫓦𫓧𫓯𫓰𫓱𫓴𫓵𫓶𫓸𫓹𫔂𫔇𫔈𫔍𫔎𫔴𫔶𫕥𫖒𫖮𫖯𫖳𫗋𫗞𫗢𫗦𫗧𫗩𫗮𫗰𫗴𫘜𫘝𫘞𫘟𫘠𫘣𫘤𫘥𫘦𫘧𫘨𫘪𫘬𫘭𫘰𫚈𫚉𫚋𫚐𫚑𫚒𫚕𫚖𫚙𫚞𫚡𫚢𫚣𫚤𫚥𫚧𫚪𫚫𫚭𫛚𫛜𫛝𫛞𫛟𫛡𫛢𫛣𫛤𫛥𫛦𫛩𫛪𫛭𫛯𫛶𫜀𫜑𫜨𫜬𫜮𫜰𫜲𫝫𫝬𫝭𫝮𫞗𫞠𫞡𫞩𫟃𫟄𫟅𫟆𫟠𫟡𫟲𫟳𫟴𫟵𫟸𫟹𫟻𫟼𫠁𫠆𫠏𫠐𫠒𫠜𫢸𫫇𫭟𫭢𫭼𫮃𫰛𫶇𫷷𫸩𬀩𬀪𬂩𬃊𬇕𬇙𬇹𬉼𬊈𬊤𬍛𬍡𬍤𬒈𬒗𬕂𬘓𬘘𬘡𬘩𬘫𬘬𬘭𬘯𬙂𬙊𬙋𬜬𬟁𬟽𬣙𬣞𬣡𬣳𬤇𬤊𬤝𬨂𬨎𬩽𬪩𬬩𬬭𬬮𬬱𬬸𬬹𬬻𬭁𬭊𬭎𬭚𬭛𬭤𬭩𬭬𬭳𬭶𬭸𬭼𬮱𬮿𬯀𬯎𬱖𬱟𬳵𬳶𬳽𬳿𬴂𬴃𬴊𬶋𬶍𬶏𬶐𬶟𬶨𬶭𬶮𬷕𬸘𬸚𬸣𬸦𬹼𬺈𬺓"
var tdc string = "〇傌㑳倲儸劚噚喎㙍懤慺掆撝擓擽棡椲㮾殰殨瀇濧灡澾潚燶璯瞜磾䃟稏穇筴籔紬絅綵繿繸薵薳藭罃䓬螮䗛訢貙䝼賰釾鐯鐥钁䦛䦟䱵䲗鮣鰆鰧䳍鳾鵁鴷鶄鶪鷉鸊龑一丁七萬丈三上下不與丏丐醜專且丕世丘丙業叢東絲丞丟兩嚴喪個丫中豐串臨丸丹爲主麗舉乃久麼義之烏乍乎乏樂乒乓喬乖乘乙乜九乞也習鄉書乩乪買亂乳乾亀了予爭事二於虧雲互五井亙亞些亜亟亡亢交亥亦產亨畝享京亭亮親亳褻亶嚲亹人億什仁仃仄僅僕仇仉今介仌仍從侖倉仔仕他仗付仙仚仞仟仡代令以仨儀仫們仰仲仵件價任份仿企伃伈伉伊伍伎伏伐休衆優夥會傴伝傘偉傳俥伢俔傷倀倫傖僞佇伯估伴伶伸伺似伽伾佃但位低住佐佑體何佗佘餘佚佛作佝佞佟你傭佤佧佩佬佯佰佳佴佶佷佺佻佼使侃侄侈侉例侍侎侏侑侗供依俠侶僥偵側僑儈儕儂儘侮侯侵侹便促俄俊俎俏俐俑俗俘俚保俞俟信俁儔儼倆儷倈儉修俯俱俳俵俶俸俺俾倌倍倏倒倓倔倘候倚倜借倡倥倦倨倩倪倬倭倮倴債值傾偃假偈偌偎偏偕做停健傯偶偷偹僂僨償傀傅傈傍傕傣儎儻儐儲儺催傲傻像僖僚僦僧僬僮僰僳僵僻儆儋儒儡兒兀允元兄充兆先光克免児兌兔兕兗黨兜兢入全八公六兮蘭共關興兵其具典茲養兼獸兿冀囅冄內冇岡冉冊再冏冒冕冗寫冚軍農冠冢冤冥冧冨冬冮馮冰沖決冴況冶冷凍冼冽淨凃悽準凇涼凋凌減湊凖凜凝幾凡鳳凪鳧憑凱凰凳兇凸凹出擊凼函鑿刀刁刃分切刈刊芻刎刑劃刓刕刖列劉則剛創初刪判刨利別剗剄刮到制刷券剎刺刻劊劌剴剁劑剃剅削剌前剮劍剔剖剜剡剝劇剩剪副割剽剿劂劈力勸辦功加務勱劣劦動助努劫劬劭勵勁勞劼劾勢勃勇勉勳勍勐勒勖勘勩募勤勺勾勿勻包匆匈匋匍匐匕化北匙匝匠匡匣匭匪匱匹區醫匼匾匿十千卅升午卉半卍華協卐卑卒卓單賣南博卜卞卟佔卡盧卣滷卦臥衛卮卯印危即卻卵卷卸巹卿廠厄廳歷厲壓厭厙龎厔廁釐厚厝原廂厴厥廈廚廄廝厹去縣叄參靉靆又叉及友雙反發叒叔叕取受變敘叛叟疊口古句另叨叩只叫召叭叮可臺叱史右叵葉號司嘆叼嘰籲喫各吆合吉吊吋同名後吏吐向嚇呂吖嗎君吝吞吟吠吡吥否吧噸吩含聽吭吮啓吱吲吳吵吸吹吻吼吽吾呀呃呆呇呈告呋呎吶嘸囈嘔嚦唄員咼嗆嗚呢呣呤呦周呫呯呱呲味呵呷呸呻呼命咀咁咂咄咆咇咋和咎詠咐咒咔咕咖咘嚨咚嚀咜噝咡咣吒咦咧諮咩咪咫咬咯咱咳咴鹹咻咽咾咿哀品哄哆哇哈哉哋哌響哎哏哐啞噠嘵嗶噦譁噲哚嚌噥哞喲哥哦哧哨哩哪哭哮哱哲哺哼哽唁唆脣唉唏唐唑唔嘜嗊嘮啢嗩喚唧唬售唯唰唱唳唵唷唼唾唿啁啃啄商啉啊啐啕啖啜啡啤啥啦嘖啪嗇囀齧嘓囉嘽啵啶啷嘯啻啼啾喀喂喃善喆喇喉喊喋喏喑喔喘喙喜喝喟喣喤喧喱喳喵噴喹喻嘍嚳嗄嗅嗉嗌嗍嗐嗑嗒嗓嗔嗖嗜嗝嗞嗟嗡嗣嗤嗥嗦嗨嗪囁嗬嗯嗲噯嗵嗷嗽嘀嘁嘈嘉嘌嘎嘏嘕噓嘚嘛嘞嘟嘡嘢嘣嚶嘧嘬囑嘲嘴嘶嘹嘻嘿噇噉噌噎噔噗噘嚕噢噤器噩噪噫噬噱噶噻噼嚅嚎嚏嚒嚓囂嚬嚯嚷嚼囊囍囔囚四囜回囟因囡團団囤囧囫園困囪圍圇囷囹固國圖囿圃圄圓圈圉圊圌圐圙圜土聖在圩圪圭圯地圳壙場圻圾址坂均坉坊坌坍坎壞坐坑坔塊堅壇壢壩塢墳墜坡坤坦坨坩坪坫坬坭坯坳坵坷坻坼坽垂垃壟壠壚垇垈型垌壘垓垕垙垚垛垞垟垠垡垢垣垤墾垧堊墊埡垮墶壋塏堖垵垸垾埂埃埇埋埌城埏埒埔埕埗塒壎堝埜埝域埠埤埪埫埭埯埲埸培基埼埽堂堆堇堋堌堍堎塹墮堙堞堠堡堤堨堪堮堰堵堺堼堽塄塅壪塈塌塍塑塔塘塝塞塥填塬塭塱塾墀墁境墅墉墒墓墕墘牆增墟墡墨墩墫墱壁壄壅壆壑壕壤士壬壯聲壱殼壺壼壹處備復夏夔夕外夙多夜夠大天太夫夬夭央夯失頭夷誇夾奪夻夼夿奩奐奄奇奈奉奮奎奏契奓奔奕獎套奘奚奠奡奢奤奧女奴奶奸她好如妃妄妝婦媽妊妍妒妓妖妗妘妙妞妟妣妤妥妨嫵嫗嬀妮妯妲妸妹妻妾姆姊始姐姑姒姓委姍姘姚姜姝姣姥姨姫姬姱姵奼姻姽姿威娃婁婭嬈嬌孌娉娌娑娓娘娜娟娠娣娥娩娛媧嫺娶娼婀婆婉婊婍婕婚婠婢婧婪嫿嬰嬋嬸婷婺婿媒媚媛媼嬃媲媳媸媾嫁嫂嫉嫌嬡嬪嫖嫘嫚嫡嫣嫦嫩嫫嬙嬉嬖嬗嬛嬬嬴嬤嬿孀子孑孓孔孕孖字存孫孚孛孜孝孟孢季孤學孨孩孿孬孮孰孱孳孵孺孽寧它宅宇守安宋完宏宒宓宕宗官宙定宛宜寶實実寵審客宣室宥宦憲宮宰害宴宵家宸容寬賓宿寂寄寅密寇富寐寒寓寢寞察寡寥寨寮寯寰寸對寺尋導対壽封射尅將尉尊小少尓爾尕尖塵尚尛尜嘗尠尤尥堯尪尬就尷屍尹尺尻尼盡尾尿局屁層屓居屈屜屆屋屌屎屏屐屑展屬屠屢屣履屨屮屯山屲屳屹屺屾嶼歲豈岈岊岌岍岎岏岐岑岔岕嶇崗峴岙嵐島岜岝岞岠岢岣岧巖岫岬嶺岱嶽岵岷岸崬巋峁嶨嶧峇峋峎峑峒峙峛峽嶢嶠崢巒峧峨峩峪峭峯峻峿崀崁嶗崍嶮崆崇崎崔崖崛崞崟崤崦崧崩嶄崮崴崽崾嵇嵊嵋嵌嵎嵖嶸嶔嵛嶁嵩嵫嵬嵯嵴嶀嶂嶍嶓嶙嶝嶲嶷嶾巔巉巌巍巛川州巡巢工左巧巨鞏巫差巰己已巳巴巷巺巽巾帀幣市布帥帆師希幃帳帕帖簾帙帚帛幟帝帶幀席幫幬帷常幘幗帽冪幄幅幌幔幕幛幞幡幢幹平年並幸幺幻幼幽廣庀広莊慶庇牀庋序廬廡庒庫應底庖店廟庚府龐廢庠庥度座庪庭庵庶康庸廎庾廉廊廒廓廖廘廙廩廮延廷建廻廿開弁異棄弄弇弈弊弋弎式弒弓引弗弘弛弟張彌弦弧弩弳弭彎弱弶彈強弼彀歸當錄彖彗彘彚彝彠形彣彤彥彧彲彩彪彬彭彰影彷役徹彼往徵徂徑待徇很徉徊律徐徒徠得徘徙徜御徥徨循徬徭微徳德徽心必憶忌忍懺忐忑忒忖志忘忙忝忠忡忤憂忪快忱念忸忻忽愾忿懷態慫憮慪悵愴怎怏怒怔怕怖怙憐思怠怡急怦性怨怩怪怯怵總懟懌恃戀恍恐恆恕恙恢恣恤恨恩恪恫恬恭息恰懇恵惡慟懨愷惻惱惲恿悃悄悉悌悍悔悖悚悟悠患悅您悪愨懸慳悞憫悰悱悲悴悸悻悼情惆驚惋惑惕惘惚惛惜惟惠惣惦懼慘懲憊愜慚憚慣惰想惴惶惹惺愁愈愉愍愎意愕愚感慍愣憤憒愧愫愳願慈慌慎懾慕慢慧慨憖慰慵慷憋憎憔憙憧憨憩憬憷憾懂懈懊懋懣懶懍懦懵懿戇戈戊戔戌戍戎戲成我戒戕或戧戰戚戛戟戡戢戤戦截戩戮戱戳戴戶戸戽戾房所扁扆扇扈扉手才扎扐撲扒打扔託扛扞扣扥扦執擴捫掃揚扭扮扯擾扳扶批扼找承技抄抉把抑抒抓投抖抗折撫拋摶摳掄搶護報抨抪披抬抱抵抹抻押抽抿拂拃拄擔拆拇拈拉拊拌拍拎拐拒拓拔拖拗拘拙招拜擬攏揀擁攔擰撥擇括拭拮拯拱拳拴拷拻拼拽拾拿持掛指挈按挎挑挓挖摯攣掗撾撻挾撓擋撟掙擠揮撏挨挪挫振挲挹挺挽捂捅捆捉捋捌捍捎捏捐捕撈損撿換搗捧捩捭據捶捷捺捻掀掂掇授掉掌掎掏掐排掖掘掠探掣接控推掩措掬掮掰擄摑擲撣摻摜揄揆揉揍描提插揖揠握揣揩揪揭揲援揶揻攬搵撳攙擱摟揯攪搌搏搐搓搔搜搞搠搡搧搪搬搭搰搴攜搽摁攝攄擺搖擯攤摒摔摘摛摞摧摩摭摸摹撂攖撅撇撐撒撕撖撙撞撤撩撬播撮撰攆擷擼攛撼擀擂擅擈操擎擒擘擻擢擤擥擦攀攢攘攥攦攫攮支收攸改攻放政故效敵敏救敕敖教敓斂敝敞敢散敦斆敬敭數敲整敷文齋斌斐斑斕鬥料斛斜斟斡斤斥斧斬斫斷斯新方施旁旃旅旋旌旎族旖旗無既日旦舊旨早旬旭旮旯旱旴旵時曠暘旺旻旼昀昂昃昄昆昉昊昌明昏易昔昕曇昝星映春昧昨昭是昱昴暱昶昺晝曨顯晁晃晅晉晌晏曬曉曄暈暉晗晚晞晟晤晥晦晧晨晬普景晰晳晴晶晷智晾暫暄𣈶暇暑暖暗暝曖暨暮暴暹暾曈曌曙曚曜曝曦曩曰曱曲曳更曷曹曼曽曾替最朁月有朊朋服朐朔朕朗望朝期朣朦木未末本札術朱朳樸朵朸機朽殺雜權杄杆杈杉杌李杏材村杓杖杜杞束槓條來杧楊榪杪杭杯傑杲杳杵杷杻杼松板極構枇枉枊枋析枕林枚果枝樅樞棗櫪枦梘棖槍楓梟枯枰枲枳架枷枸枹柁柃柄柏某柑柒染柔柘柚櫃柞檸查柩柬柮柯柱柳柴檉柿梔栃柵栆標棧櫛櫳棟櫨櫟欄樹栒栓棲栗栘栜栝栟校栢栩株栱栲栳樣核根栻格栽欒桀桁桂桃桄桅框案桉桊桌桎桐桑桓桔桕椏橈楨檔榿橋樺檜槳樁樳桫桯桲桴桶桷桹梁梂梃梅梆梏梓梗梡梢梣夢梧梨梫梭梯械梳梵梶檮棶槤檢梲欞棆棉棋棍棒棓棕棘棚棠棣棨棪棫棬森棯棱棵棺棻棽椀槨椅椋植椎椑椒槼櫝槧槶欏樿橢槮椰椴椹椽椿楂楔楗楚楝楞楠楢楣楦楩楪楫楮楯楷楸楹樓楽概榃欖榲榆櫬櫚櫸榎榔榕榛榜樧榧榨榫榭榴榷榻榼榾槁槃槇槊槌槎槐槑様檟檻檳櫧槭槲槺槽槿樊樗樟模樨橫檣櫻樵樽樾橄橇橘橙橛橡櫫橦櫥櫓櫞檀檄檎檐檗檞檠檦檨檁檫檬檽櫔欎欠次歡欣歟歐欯欲欺款歃歆歇歉歌歙止正此步武歧歩歪歰歹死殲歿殃殄殆殤殉殊殘殍殞殮殖殫殠殯殪殳毆段殷殿毀轂毅毋母每毒毓比畢毖毗毘斃毛氈毫毯毳毿毷毽氅氆氌氉氏氐民氓氣氕氖気氘氙氚氛氟氡氫氤氦氧氨氬氪氮氯氰氳水永氹氽氿汀汁求汆匯汈漢汊汐汕汖汗汛汜汝汞江池污湯汧汨汩汪汫汭汰汲汴汶洶汽汾沁沂沃澐沅沆沇沈沉沌沏沐沓沔沘沙沚沛溝沒沢灃漚瀝淪滄渢潙滬沫沭沮沯沱沲河沶沸油治沼沽沾沿泃泄泅泉泊泌泐泓泔法泖泗泘泙泛濘泠泡波泣泥注淚泫泮泯泰泱泳泵澩瀧瀘濼瀉潑澤涇潔洄洇洈洊洋洌洎洑灑洗洙洚洛洞洣津洧洨洪洫洭洮洱洲洳洵洸洹洺活窪洽派流浹浄淺漿澆湞溮濁測澮濟瀏滻渾滸濃潯濜浙浚浛浜浞浠浣浦浩浪浬浭浮浯浰浴海浸塗涅消涉湧涎涑涓涔涕涘涙涗濤澇淶漣潿渦溳渙滌潤澗漲澀涪涫涮涯液涴涵涸涿澱淄淅淆淇淋淌淑淖淗淘淙淜淝淞淠淡淤淦淫淬淮淯深淳混淹添淼清淵淥漬瀆漸澠漁渕瀋滲渚渝渠渡渣渤渥溫渭港渰渲渴遊渺渼湃湄湉湍湎湓湔湖湘湛湜湟湫湮湲湳湴湻湼灣溼濚潰濺漵漊溉溍溏源溘溜溞溟溢溥溧溪溯溱溴溶溷溺溻滁滂滃滆滇滋滍滏滑滓滔滕潷滘滾滯灩灄滿瀅濾濫灤滧濱灘澦滳滴滹漂漆漈漉漋漏漓演漕漖漠漥漩漪漫漭漯漱漳漴漷漹漼漾瀠瀟瀲濰潘潛潝潞潟潢潦潩潭潮潲瀦潸潺潼潾澂澄澈澉澌澍澎瀂瀾澡澥澧澪澳澴澶澹激濂濉瀨瀕濞濠濡濮濯瀌瀍瀎瀑瀚瀛瀞瀣瀬瀼灈灊灌灝灞火滅燈灰灴靈竈灸灼災燦煬炁炅炆爐炊炎炒炔炕燉炘炙炛煒熗炫炬炭炮炯炳炷炸點炻煉熾爍爛烴烈烊烔烘烙燭烜烝煙烤煩燒燁燴燙燼熱烯烷烹烺烽焉焊焌焑焓煥燜焗燾焙焚焜焦焯焰焱然煅煊煌煎煜煞煤煦照煨煮煲煳熅煸煺煽熀熄熇熊燻熔熘熙熛熟熠熥熨熬熳熵熹燃燊燎燔燕燚燥燧燮爀爆爨爪爬愛爵父爺爸爹爻爽爿牁牂片版牌牘牒牙牛牝牟牡牢牤犛牧物牯牲牽特犧牻犀犁犄犆犇犢犋犍犏犒犟犬犯犰犴狀獷獁猶狂狄狽狉狍狎狐狒狗狙獮獰狠狡狩獨狹獅獪猙獄猻狳狴狷狸狺狻狼猁獫猄猇猊獵猓獼猖猗猛猜猝猞玀猢猥猩豬貓蝟獻猯猱猴猷猾猿獂獉獐獒獕獗獠獬獺獴獾玄率玉王玎璣玓玕玖玘璵瑒瑪玟玡玢玥玩玫玭瑋環現瑲玲玳玷玹璽玻珀珂珅珈珉珊珍珏琺瓏珙珞珠珣珥珧珩珪班璫琿珵珸珺珽球琅理琇琉琊琍璡璉瑣琚琛琢琥琦琨琪琬琮琯琰琳琴琵琶瓊瑁瑄瑕瑗瑙瑚瑛瑜瑞瑟瑢瑭瑮瑰瑤璦璸瑾璀璃璆璇璈璋瓔璐璘璜璞璟璠璧璨璩璪瓚瓜瓠瓢瓣瓤瓦甕甌瓴瓶瓷瓿甄甍甑甗甘甙甚甜生甡甥用甩甪甫甬甭田由甲申甴電甶男甸町畫甽甾暢畈畊畋界畎畏畔畖留畚畛畜畤略畦番畬畲疇畸畹畽畾畿疁疃疆疍疏疑疔癤療疙疚疝瘧癘瘍疣疤疥疫癧瘲瘡瘋皰疲疳痾疵疸疹疼疽疾痂痄病症癰痙痊痍癢痔痕瘂痘痛痞痢痣痤痦痧癆瘓癇痰痱痲痳癡痹痼痿瘀瘁癉瘮瘊瘌瘐瘞瘻瘙瘟瘠瘢瘤瘦瘩癟癱瘰瘳瘴瘸癮癭癀癌癔癖癜癩癬癲癯癸登白百癿皁的皆皇皈皋皎皚皓皕皖皙皛皤皮皺皸皴皿盂盅盆盈益盍盎盞鹽監盒盔蓋盜盤盛盟盥盦盩盭目盯盱盲直相盹盼盾省眄眇眈眉看瞘眙真眠眣眥眨眩矓眭眯眴眵眶眷眸眺眼着睜睇睞瞼睚睛睡睢督睥睦睨睫睬睹睽睾睿瞀瞄瞅瞶瞋瞌瞎瞑瞞瞟瞠瞥瞧矚瞪瞫瞬瞭瞰瞳瞵瞻瞽瞿矍矗矛矜矞矢矣知矩矯矬短矮石矴磯矸矽礬礦碭碼砂砌砍砑砒研磚硨硯碸砝砟砠砢砣砥砦砧砩砫砬砭砰砳破砵砷砸砹礪礱砼礫礎硜硅硇硋硌硍硎硐硒碩硤磽磑礄硝硠硣硪硫硬硭確磠礆硼硿碁碇碉碌礙碎碑碓碔碗碘碚磧磣碟碡碣碥碧碰鹼碲碳碴碶碾磁磅磉磊磋磏磐磕磙磛磜磡磨磬磲磴磷磹磺磻礁礅礓礞礤礳礴示禮礽社祀祁祂禡祈祉祊祋禕祓祖祗祚祛祜祝神祟祠禰祤祥票祭禎禱禍祹祺稟禁祿禪禇福禚禛禧禹禺離禽禾秀私禿稈秉秋種科秒秕祕租秣秤秦秧秩秫秭積稱秸秺移穢穠稀稃稊程稍稅稔稗稚稞稠穌稲穩稷稹稻稼稽稿穂穆穋穡穗穭穰穴究窮穹空穽穿突竊窄窈窊竅窵窯窒窕窖窗窘竄窩窟窠窣窺竇窨窶窰窳窸窿竂立竑豎站竜競竟章竣童竦竭端竴竷竹竺竽竿篤笆笈笊筍笏笑筆筧笙笛笞笠笢笤符笨笪笫第笮笹箋籠籩等筋筌筏筐築筒答策篳篩簹箏筠筮筱筲筵筷筸籌筻篔籤篠簡箅箍箐籙箔箕箖算箜管箣簀篋籜籮簞簫箬箭箱箴箸篁篆篇篌簣篒簍篙篛篝篡篥篦籃籛籬篷篼篾簇簌簏簕籪簧簪簰簸簿籟籍籰米糴類秈籽粉粑粒粕粗粘糶糲粞粟粵粥粦粨糞粬糧粱粲粳粹粼糉精糝糅餱糊糌餈糕糖糗糙糜糟糠糥糨糯系紊素索緊紫累絫絮縶綦緪縻繁繇繖繙纂糾紆紅紂纖紇約級紈纊紀紉緯紜紘純紕紗綱納紝縱綸紛紙紋紡紵紖紐紓線紺紲紱練組紳細織終縐絆紼絀紹繹經紿綁絨結絝繞絰絎繪給絢絳絡絕絞統綆綃絹繡綌綏絛繼綈績緒綾續綺緋綽鞝緄繩維綿綬繃綢綯綹綣綜綻綰綠綴緇緙緗緘緬纜緹緲緝縕繢緦綞緞緶緱縋緩締縷編緡緣縉縛縟縝縫縗縞纏縭縊縑繽縹縵縲纓縮繆繅纈繚繕繒繮繾繰繯繳纘缶缸缺罌罄罐網罔罕羅罘罰罟罡罷罨罩罪置署罳羆罹罻罾羈羊羌美羔羚羞羥羨羣羧羫羯羰羲羸羹羼羽羿翀翁翃翅翊翌翎翔翕翹翽翬翟翠翡翥翦翩翰翱翳翻翼耀老考耄者耆耈耋而耍耐耒耔耕耗耘耙耠耮耦耬耨耩耪耳耵耶耷聳恥耽耿聶聃聆聊聾職聹聒聯聘聚聣聵聰聿肅肄肆肇肉肋肌肏肓肖肘肚肛肜肝肟腸股肢膚肥肩肪肫骯肯肱育餚肷肸肺肼肽腎腫脹脅胂胃胄膽背胍胎胐胖胗胙胚胛勝胝胞胡胤胥朧腖胩臚脛胭胯胰胱胲胳胴膠胸胺胼能脂脆脈脊膾脎髒臍腦脒膿臠脖脘腳脬脯脫脲腡臉脾脿腄腆腈臘腋醃腐腑腓腔腕膕腙腚腥腧腩齶腮腰腱腴腹腺膩靦膃騰腿膀膂膈膊膏臏膘膛膜膝膦膨膳膺羶臀臁臂臃臆臊臌臑臢臣臧自臬臭至致臵臶臻臼臾舀舁舂舅輿舌舍舐舒舔舖舛舜舞舟舢艤舥舨航舫般艦艙舲舵舶舷舸船艫舾艄艇艉艏艘艚艮良艱色豔艴艸藝艽艾艿節芃羋芊芋芍芎芏芐芑芒芔薌芘芙蕪芝芟芡芥蘆芨芩芪芫芬芭芮芯芰花芳芴芶芷芸芹芽芾芿蓯苄葦藶苉苊莧萇蒼苧蘇苑苒苓苔苕苗苘苛苜苝苞苟苡苣苤若苦苨苫苯英苳苴苷蘋苾茀茁茂範茄茅茆茇茈茉茋茌莖蘢茐蔦塋煢茖茗茚茛茜茡繭茨茫茬茭茯茱茴茵茶茸茹茺茻茼荀荃荄荊荇草荌荏薦荑荒荔荖荘薘莢蕘蓽萴蕎薈薺蕩榮葷滎犖熒蕁藎蓀蔭蕒葒葤藥荳荵荷荸荻荼荽蒞莆莉莋莎莒莓莕莘莙莜莞莠莨莩莪莫莰萊蓮蒔萵薟獲蕕瑩鶯蓴莽菀菁菅菇菈菉菊菌菍菏菓菔菖菘菜菝菟菠菡菥菧菩菪菫菰菱菲菸菽萁萂萃萄萆萋萌萍萎萏萐萘蘀萜蘿螢營縈蕭薩萩萱萸萹萼落葆葑著葙葚葛葜葡董葩葫葬葭蔥葳葵葶葸葺蒕蒂蕆蒈蕢蔣蔞蒎醟蒗蒙蒜蒡蒨蒯蒲蒴蒸蒹蒺蒽蒾蒿蓁蓂蓄蓇蓉蓊蓍蓐蓑蓓蓖藍薊蘺蓢蕷鎣驀蓨蓬蓼蓿虆蔃蔈蔌蔍蔑蔓蔗蔚蔟蔡蔫蔬蔴蔵薔蔸蘞藺蔻藹蔽蕃蕄蕈蕉蕊蕌蕗蕙蕤蕨蕫薀蘄蘊蕹蕺蕾薄薅薇薏薛薜薢薤薪薫藪薯薰薷藁藉藏藐蘚藕藜藟藠藤藦藨藩藻藿蘂蘅蘑櫱蘘蘧蘩蘸蘼虎虜虐慮虒虔虛虞虢蟲虯蟣蝨虵虹虺虻虼雖蝦蠆蝕蟻螞蠁蚆蚊蚋蚌蚍蚓蠶蚖蚜蠔蚣蚤蚧蚩蚪蜆蚭蚯蚰蚱蚲蚴蚶蚺蛀蛄蛆蛇蛉蠱蛋蠣蟶蛐蛑蛔蛙蛛蛞蛟蛤蛭蠻蟄蛺蟯螄蠐蛸蛹蛾蜀蜂蜃蜇蜈蜉蜊蜍蜒蜓蛻蝸蜘蜚蜜蠟蜢蜣蜥蜮蜱蜴蜷蜻蜾蜿蠅蟈蟬蝌蠍蝓蝗蝙蝛蝠蝣蝤蝥蝮蝰蝲蝴蝶螻蝽蠑螿螂螃螅螈螋融螓螟螠螣蟎螫螬螭螯螱螲螳螵螺螽蟀蟆蟊蟋蟌蠨蟑蟒蟖蟛蟠蟥蟮蟷蟹蟾蠃蠊蠋蠓蠕蠡蠢蠵蠹血衄釁行衍銜衖街衙衡衢衣補表衩衫襯袞衰衲衷袁袂襖嫋褘袈袋袍袒袖襪袢袤袪被襲襏袱袾裁裂裝襠褌裎裒裔裕裘裙裟褳襝褲襉裨裰裱裳裴裸裹褂褎褐褒褓褔褙褚褸褡褥褪襤褶襁襄襴襞襟襻西要覃覅覆覌見觀覎規覓視覘覽覺覬覡覿覥覦覯覲覷角觜觴解觥觸觶觻觽言訇誾訾讋詹譽謄誓謇謦警譬計訂訃認譏訐訌討讓訕訖訓議訊記訒講諱謳詎訝訥許訛論訩訟諷設訪訣證詁訶評詛識詗詐訴診詆謅詞詘詔詖譯詒誆誄試詿詩詰詼誠誅詵話誕詬詮詭詢詣諍該詳詫諢詡譸誡誣語誚誤誥誘誨誑說誦誒請諸諏諾讀諑誹課諉諛誰諗調諂諒諄誶談讅誼謀諶諜謊諫諧謔謁謂諤諭諼讒諳諺諦謎諞諝謨讜謖謝謠謗諡謙謐謹謾謫譾謬譚譖譙讕譜譎讞譴譫讖谷豁豆豇豉豊豌豕豚象豢豪豫豶豳豸豹豺貂貅貉貌貎貒貔貘賨貝貞負貟貢財責賢敗賬貨質販貪貧貶購貯貫貳賤賁貰貼貴貺貸貿費賀貽賊贄賈賄貲賃賂贓資賅贐賕賑賚賒賦賭齎贖賞賜贔賙賡賠賧賴賵贅賻賺賽賾贗贊贇贈贍贏贛赤赦赧赬赫赭走赳赴趙趕起赸趁趄超越趨趔趟趣趲足趴趵躉趺趼趾趿躍蹌跆跋跌跎跏跐跑蹠跗跚跛距躒跟跤跨跩跪跬路跳踐躂蹺蹕躚跺躋踅踉踊躊踎踏踝踞踟踢踩蹤躓踮躑踱踵踹踺踽蹀蹁蹂蹄蹇蹈蹉蹊蹋蹍躡蹣蹚蹡蹦蹩蹬蹭躕蹲蹴蹶蹼躥躁躅躇躪躦身躬軀躲躺車軋軌軒軑軔轉軛輪軟轟軲軻轤軸軹軼軤軫轢軺輕軾載輊轎輈輇輅較輒輔輛輦輩輝輥輞輬輟輜輳輻輯轀輸轡轅轄輾轆轍轔辛辜辭闢辣辨辯辪辮辬辰辱邊辺遼達辿遷迂迄迅過邁迎運近迓返還這進遠違連遲迢迤迥迦邇迪迫迭迮述逕迷迸跡迺追退送適逃逄逅逆選遜逋逍逎透逐逑遞途逖逗通逛逝逞速造逡逢逥邐逮逯逵逶逸邏逼逾遁遂遇遍遏遐遑遒道遺遛遢遣遙遨遭遮遴遵遽避邀邂邃邈邋邑鄧邕邗邙邛鄺邠邡邢那邦邨邪鄔郵邯邰邱邳邴邵邸鄒鄴鄰邽邾鬱郃郄郅郇郊郎郟鄶鄭鄆郗郚郛郜郝郞郡郢郤酈鄖部郪郫郭郯郴鄲都郾郿鄀鄂鄃鄄鄌鄑鄗鄙鄚鄜鄞鄠鄡鄢鄣鄨鄮鄯鄱酇酃酄酆酉酊酋酌配酏酐酒酗酚酜醞酞酡酣酥醱酩酪酬酮酯酰醬酵酶酷酸酹釅釃釀醇醉醋醌醍醐醑醒醘醚醛醝醪醭醮醯醴醺採釉釋裏重野量金釜釰鑑鑾鋆鏨鍌鎏鏖鐾鑫釓釔針釘釗釙釕釷釺釧釤鈒釩釣鍆釹鍚釵鈃鈣鈈鈦鉅鈍鈔鍾鈉鋇鋼鈑鈐鑰欽鈞鎢鉤鈧鈁鈥鈄鈕鈀鈺錢鉦鉗鈷鉢鈳鉕鈽鈸鉞鑽鉬鉭鉀鈿鈾鐵鉑鈴鑠鉛鉚鉋鈰鉉鉈鉍鈮鈹鐸鉶銬銠鉺鋩錏銪鋮鋏鋣鐃銍鐺銅鋁銱銦鎧鍘銖銑鋌銩銛鏵銓鎩鉿銚鉻銘錚銫鉸銥鏟銃鐋銨銀銣鑄鐒鋪鋙錸鋱鏈鏗銷鎖鋰鋥鋤鍋鋯鋨鏽銼鋝鋒鋅鋶鐦鐧銳銻鋃鋟鋦錒錆鍺鍩錯錨錛錡鍀錁錕錩錫錮鑼錘錐錦鑕鍁錈鍃錇錟錠鍵鋸錳錙鍥鍈鍇鏘鍶鍔鍤鍬鍛鎪鍠鍰鎄鍍鎂鏤鎡鐨鎇鏌鎮鎛鎘鑷钂鐫鎳鎿鎦鎬鎊鎰鎵鑌鎔鏢鏜鏝鏍鏰鏞鏡鏑鏃鏇鏐鐔鐐鏷鑥鐓鑭鐠鑹鏹鐙鑊鐳鐶鐲鐮鐿鑔鑣鑞鑱鑲長門閂閃閆閈閉問闖閏闈閒閎間閔閌悶閘鬧閨聞闥閩閭闓閥閣閡閫鬮閱閬闍閾閹閶鬩閿閽閻閼闡闌闃闠闊闋闔闐闒闕闞闤阜隊阡阪阮阱防陽陰陣階阻阿陀陁陂附際陸隴陳陘陋陌降限陑陔陝陛陟陡院除隯隉隕險陪陬陭陲陵陶陷隃隅隆隈隋隍隨隱隔隗隘隙障隧隰隸隼雋難雀雁雄雅集僱雉雊雌雍雎雛雒雕雟讎雨雩雪雯雱靂零雷雹霧需霽霄霅霆震霈黴霍霎霏霓霖霛霜霞霢霨霪靄霰露霸霹霾青靚靝靖靜靛非靠靡面靨革靬靳靴靶靺靼鞅鞋鞍韃鞽鞔鞘鞞鞠鞣鞥鞨鞭韉韝韋韌韍韓韙韞韜韭韮音韻韶頁頂頃頇項順須頊頑顧頓頎頒頌頏預顱領頗頸頡頰頲頜潁熲頦頤頻頮頹頷頴穎顆題顒顎顓顏額顳顢顛顙顥纇顫顬顰顴颿風颺颭颮颯颶颸颼颻飀飄飆飈飛食饗饜餐餮饕飣飢飥餳飩餼飪飫飭飯飲餞飾飽飼飿飴餌饒餉餄餎餃餅餑餖餓餒餕餜餛餡館餷饋餶餿饞饁饃餺餾饈饉饅饊饌饢首馗香馥馨馬馭馱馴馳驅馹駁驢駔駛駟駙駒騶駐駝駑駕驛駘驍罵駰驕驊駱駭駢驫驪騁驗騂駸駿騏騎騍騅騌驌驂騙騭騤騷騖驁騮騫騸驃騾驄驏驟驥驦驤骨骭骰骴骶骷骸骹骺骼髀髁髂髃髏髖髕髑髓髗高髤髥髦髫髭髯髹髻鬃鬈鬢鬘鬟鬣鬹鬻鬼魁魂魃魄魅魆魘魎魍魏魑魔魣鮗鮧鮻鯥鰗鱵魚魛魢魷魨魯魴䰾魺鮁鮃鮎鱸鮋鮓鮒鮊鮑鱟鮍鮐鮭鮚鮪鮞鮦鰂鮜鱠鱭鮫鮮鮺鯗鱘鯁鱺鰱鰹鯉鰣鰷鯀鯊鯇鮶鯽鯒鯖鯪鯕鯫鯡鯤鯧鯝鯢鯰鯛鯨鰺鯴鯔鱝鰈鰏鱨鯷鰮鰃鰓鱷鰍鰒鰉鰁鱂鯿鰠鰲鰭鰨鰥鰩鰟鰜鰳鰾鱈鱉鰻鰵鱅䲁鰼鱖鱔鱗鱒鱯鱤鱧鱣䲘鵎鵙鵼鶜鷈鳥鳩雞鳶鳴鳲鷗鴉鶬鴇鴆鴣鶇鸕鴨鴞鴦鴒鴟鴝鴛鷽鴕鷥鷙鴯鴰鵂鴴鵃鴿鸞鴻鵐鵓鸝鵑鵠鵝鵒鷳鵜鵡鵲鶓鵪鵾鵯鵬鵮鶉鶊鵷鷫鶘鶡鶚鶻鶖鷀鶥鶩鷊鷂鶲鶹鶺鷁鶼鶴鷖鸚鷓鷚鷯鷦鷲鷸鷺䴉鸇鷹鸌鸏鸛鸘鹺鹿麂麇麈麋麒麓麝麟麥麩麴麪麻麾黃黌黍黎黏黑黒黔默黛黜黝黟黠黶黢黥黧黷黲黯黽黿鼂鼉鼎鼐鼓鼙鼟鼠鼢鼬鼯鼱鼷鼴鼻鼾齁齉齊齏齒齔齕齗齟齡齙齠齜齦齬齪齲齷龍龔龕龜䥑鎶郎凉儣俓儭剾勑嗰𠮷哯囃𠳐𠵼𠺗𡐤壈孻嵼嶈嶘𢆯愻憹憢懀𢣴摋擫斅斸腪脥𣏌槫𣏴桱𣐿𣒻樠欓檭欘殢𣬠𣬶𣭲湋潕𣴓𣴣𣶏濆灙熌爖熚熉㷿𤉎𤊐𤊞𤊻熡𤏳玁𤟥𤢗𤧛𤨅瓛𤬪𤭢癐皟瞤礒𥙿竚篘篸𥻗𥻵緷綀縺緸緰繻朥膢蓧爇𧈢𧊒𧊕蠙蠀𧏡蠾𧒽襰𧟄詀𧴖𧴪賟𧿹躘𨁂躝軉𨥈𨥤𨦡𨨗𨮁𨰘𨰜釳鈠鈋鈲鈯鉁銶鍄錂鏆鎯鍮鎝鐄鏉鐎鐏閍𨺙𩇐顃颰颷颾餸駚駧駶騔騝騟鬖𩵚𩷓𩷕𩷶𩻸鯶鮟鮸鯱鱇鴜鷨鵚鷔麨麳𪕨𪖈凙勣唓嚛嘺嗹圞塿孇嬻寠㞞屩輋巘幝廧憸摐擟掚檵欇溡灒爥獊猌瑽瑻畼盨睍竱簂𫃎糺紟絙繷繨纚綖絺綟緤縍縸縰繂繶纁羵蔿蒭蕝薆蟜蟳襘襀襵詓詑詷譑誂譨誺諴諯謏謱謉謯譞豵賝蹻軏轣軜軷軨軿輢輖輗輨輷輮轊轇轗轠遱鄟鄳醶釨鈇銈銊鐈鉾鋠鋗錽錤鍉鎞鎙鐇鐍閵闑霣韠顗頫頵飋飦飵餔餗饠餭䭔饘馼駃駞駊駤駻騃騉騊騄騠騵騱騻驙鱮魟鱄䱀鮅鮄鰤鮆鯆鯬鯞鰋鯾鰦鰕鰽鱊鱢鱲鳽鴀鴅鴃鸗鴔鸋鴥鴐鵊鴮鴳鴽鵟鶭鶒鷐麷䶕齰齴齾龓婡嬇孆孄潣爧爃璊絍綋綡緟譂誴釚釲鈖鈗鉽鉷銂鐽鑉頍𩵦魽鱆齯僤噁塸埨𡑍墠娙嵽廞彄暐晛梜櫍澫浿漍熰燖燀瓅璗璕礐𥗽篢紃紞絪綎綄綪綝綧縯纆纕蔄虉蝀訏詝諓詪諲諟譓軝輶鄩醲釴錀鋹釿鉥鉮鑪鉧𨧀鋐錞𨨏鍭鎓鏏𨭎𨭆鏻鐩闉隑隮隤頔頠駓駉駪駼騑騞驎鮈鮀鮠鮡鯻鱀鰶鱚鵏鶠鸑鶱鷟齘齮齼"
var cncpart = `疋釆々⺁⺄⺋⺌⺗⺧⺪⺮⺳⺶⺷⺻⻊ㄅㄆㄇㄈㄉㄊㄋㄌㄍㄎㄏㄐㄑㄒㄓㄔㄕㄖㄗㄘㄙㄚㄛㄜㄝㄞㄟㄠㄡㄢㄣㄤㄥㄦㄧㄨㄩ䒑一丂丄丅丆丌丒丗丠両丨丩丬丱丳丶丷丿乀乁乂乄久乆乇乊乑乕乙乚乛亅亍亓亖亠亻亼亽仏仝仮佥冂冊冖冫凵刂勹匚匸卝卩厶右囗夂夊宀尢尣巜左廴廾彐彑彡彳忄扌攴攵旡歺氵灬爫牜犭疒癶礻禸糹纟罒罓耂肀艹虍衤襾覀讠辶釒钅阝飠饣髟鬥鬲龰龴龵龶龷龸龹龺龻𠂉𠂒𠂔𠂢𠂤𠂩𠃄𠃊𠃋𠃌𠃍𠃎𠃏𠃑𠃓𠄌𠄎𠬝𡭔𡿦𡿨𢎘𤇾𦍌𦥯𧾷𩙿𫇦𭕄` //简体中文部首偏旁
var cnzy = "àáèéêìíòóôùúüāćčēěīōšūżžǎǐǒǔǘǚǜɡˆˇˈˉˊˋㄅㄆㄇㄈㄉㄊㄋㄌㄍㄎㄏㄐㄑㄒㄓㄔㄕㄖㄗㄘㄙㄚㄛㄜㄝㄞㄟㄠㄡㄢㄣㄤㄥㄦㄧㄨㄩ丨"                                                                                                                                                          //汉字注音符号
var cnp string = "¥§·»Σ฿–—―‘’“”†•…′″‴›※€℅∕≦≧⊿─│┅═■▪▲△►▼▽◆◎●★☆♀♂✓、。〃〈〉《》「」『』【】〔〕〖〗〝〞㊣丨︰︵︶︷︸︹︺︻︼︽︾︿﹀﹁﹂﹃﹄﹋﹏！＂＃＄％＆＇（）＊＋，－．／：；＜＝＞？＠［＼］＾＿｀｛｜｝～￠￡￥"
var cndigit string = "⁰ ¹ ² ³ ⁴ ⁵ ⁶ ⁷ ⁸ ⁹ⓣⓤⓥⓦⓧⓨⓩ⓪⓫⓬⓭⓮⓯⓰⓱⓲⓳⓴⓵⓶⓷⓸⓹⓺⓻⓼⓽⓾⓿①②③④⑤⑥⑦⑧⑨⑩⑪⑫⑬⑭⑮⑯⑰⑱⑲⑳⑴⑵⑶⑷⑸⑹⑺⑻⑼⑽⑾⑿⒀⒁⒂⒃⒄⒅⒆⒇⒈⒉⒊⒋⒌⒍⒎⒏⒐⒑⒒⒓⒔⒕⒖⒗⒘⒙⒚⒛０１２３４５６７８９①②③④⑤⑥⑦⑧⑨⑩ⅠⅡⅢⅣⅤⅥⅦⅧⅨⅩⅪⅫ㈠㈡㈢㈣㈤㈥㈦㈧㈨㈩⑴⑵⑶⑷⑸⑹⑺⑻⑼⑽⑾⑿⒀⒁⒂⒃⒄⒅⒆⒇⒈⒉⒊⒋⒌⒍⒎⒏⒐⒑⒒⒓⒔⒕⒖⒗⒘⒙⒚⒛⒜⒝⒞⒟⒠⒡⒢⒣⒤⒥⒦⒧⒨⒩⒪⒫⒬⒭⒮⒯⒰⒱⒲⒳⒴⒵ⒶⒷⒸⒹⒺⒻⒼⒽⒾⒿⓀⓁⓂⓃⓄⓅⓆⓇⓈⓉⓊⓋⓌⓍⓎⓏⓐⓑⓒⓓⓔⓕⓖⓗⓘⓙⓚⓛⓜⓝⓞⓟⓠⓡⓢⓣⓤⓥⓦⓧⓨⓩ❶❷❸❹❺❻❼❽❾❿➀➁➂➃➄➅➆➇➈➉➊➋➌➍➎➏➐➑➒➓"
var cnac = "ＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ"
var cnseldom = "㎡㎏㎎㎏㎐㎑㎒㎓㎔㎕㎖㎗㎘㎙㎚㎛㎜㎝㎞㎟㎠㎡㎢㎣㎤㎥㎦㎧㎨㎩㎪㎫㎬㎭㎮㎯㎰㎱㎲㎳㎴㎵㎶㎷㎸㎹㎺㎻㎼㎽㎾㎿㏀㏁㏂㏃㏄㏅㏆㏇㏈㏉㏊㏋㏌㏍㏎㏏㏐㏑㏒㏓㏔㏕"
var textmr *regexp.Regexp = regexp.MustCompile("(?ism)^[" + cncpart + cnac + cndigit + cnseldom + enchars + cnzy + cnp + digits + enptrs + cnp + cnac + mathsyms + chsps + tunits + comesyms + enchars + enphoc + cnc + gkc + "]+$") //full match regex
var jpc = "⛻ぁあぃいぅうぇえぉおかがきぎくぐけげこごさざしじすずせぜそぞただちぢっつづてでとどなにぬねのはばぱひびぴふぶぷへべぺほぼぽまみむめもゃやゅゆょよらりるれろゎわゐゑをん゛゜ゝゞァアィイゥウェエォオカガキギクグケゲコゴサザシジスズセゼソゾタダチヂッツヅテデトドナニヌネノハバパヒビピフブプヘベペホボポマミムメモャヤュユョヨラリルレロヮワヰヱヲンヴヵヶーヽヾ両丼乄乗仏仮価倣値倶倹働円処凧凩剣剤剰労効勧勲匁匂単厳収呉呑呪咲喰営噂噛噺嚢囲図圏圧垪埴堀塀塁塙塚塩増壊壌売壷変奨姉娯婲嬢嬶宍寛専尭峠嶋嶌巣巻帯帰庁廃弔弾彫従徴応悩惇懐戻払扖扨扱抜択拝拠拡挙挿捜捨掲揃揺搾摂撃撚斉斎旛晩暁暦枠枩枬査栄桛桜桝桟梻椙検楕楾楿榁榊槙槻樋権橸橿歓歯歳歴殻毎毬汎汚沖涜渇済渉渋渓満溌滝為焼燵犠狛猟獣珱瑠瓲甅産甦畑畠畳疎癒発皐県眞砕砲祇祐稜穀穏穣穫窓竪笘篭簓簗籡粋粏粛粧糸紦経絵絶継続綛総緑緻縁縄縦縨繊纐罀羪翫耴聡聢聴脇脩脳臓舎舗舘舩艝艶苅苆萙蒅蓙薬蛍螥螦螩蟇袴裃製裾複褝襅襷覇覚覧観訳証誌説読諌謡譲讃賛贋躮躵躻躾軈転軣軽辻込逓週遅郷酔酛酢醤醸釈鈨鈬鉄鉱銕銭銯鋭鋲鋳錬録錺錻鍼鎌鎹鎺鐘鑓閊閑関閲闘陥険隠隣隷隻雑雫霊靍鞐頚頬頼顔顕飅駄駅駆騒験騨髄髪魞魸鮱鮲鯐鯑鯲鯳鰚鰰鱛鱩鱫鱰鴎鴬鵆鵇鵥鶍鶎鶏麿鼡齢🈂🈓"
var jpcfr = rsr("(?ism)[" + jpc + "]+")
var krc = `가각갂갃간갅갆갇갈갉갊갋갌갍갎갏감갑값갓갔강갖갗갘같갚갛개객갞갟갠갡갢갣갤갥갦갧갨갩갪갫갬갭갮갯갰갱갲갳갴갵갶갷갸갹갺갻갼갽갾갿걀걁걂걃걄걅걆걇걈걉걊걋걌걍걎걏걐걑걒걓걔걕걖걗걘걙걚걛걜걝걞걟걠걡걢걣걤걥걦걧걨걩걪걫걬걭걮걯거걱걲걳건걵걶걷걸걹걺걻걼걽걾걿검겁겂것겄겅겆겇겈겉겊겋게겍겎겏겐겑겒겓겔겕겖겗겘겙겚겛겜겝겞겟겠겡겢겣겤겥겦겧겨격겪겫견겭겮겯결겱겲겳겴겵겶겷겸겹겺겻겼경겾겿곀곁곂곃계곅곆곇곈곉곊곋곌곍곎곏곐곑곒곓곔곕곖곗곘곙곚곛곜곝곞곟고곡곢곣곤곥곦곧골곩곪곫곬곭곮곯곰곱곲곳곴공곶곷곸곹곺곻과곽곾곿관괁괂괃괄괅괆괇괈괉괊괋괌괍괎괏괐광괒괓괔괕괖괗괘괙괚괛괜괝괞괟괠괡괢괣괤괥괦괧괨괩괪괫괬괭괮괯괰괱괲괳괴괵괶괷괸괹괺괻괼괽괾괿굀굁굂굃굄굅굆굇굈굉굊굋굌굍굎굏교굑굒굓굔굕굖굗굘굙굚굛굜굝굞굟굠굡굢굣굤굥굦굧굨굩굪굫구국굮굯군굱굲굳굴굵굶굷굸굹굺굻굼굽굾굿궀궁궂궃궄궅궆궇궈궉궊궋권궍궎궏궐궑궒궓궔궕궖궗궘궙궚궛궜궝궞궟궠궡궢궣궤궥궦궧궨궩궪궫궬궭궮궯궰궱궲궳궴궵궶궷궸궹궺궻궼궽궾궿귀귁귂귃귄귅귆귇귈귉귊귋귌귍귎귏귐귑귒귓귔귕귖귗귘귙귚귛규귝귞귟균귡귢귣귤귥귦귧귨귩귪귫귬귭귮귯귰귱귲귳귴귵귶귷그극귺귻근귽귾귿글긁긂긃긄긅긆긇금급긊긋긌긍긎긏긐긑긒긓긔긕긖긗긘긙긚긛긜긝긞긟긠긡긢긣긤긥긦긧긨긩긪긫긬긭긮긯기긱긲긳긴긵긶긷길긹긺긻긼긽긾긿김깁깂깃깄깅깆깇깈깉깊깋까깍깎깏깐깑깒깓깔깕깖깗깘깙깚깛깜깝깞깟깠깡깢깣깤깥깦깧깨깩깪깫깬깭깮깯깰깱깲깳깴깵깶깷깸깹깺깻깼깽깾깿꺀꺁꺂꺃꺄꺅꺆꺇꺈꺉꺊꺋꺌꺍꺎꺏꺐꺑꺒꺓꺔꺕꺖꺗꺘꺙꺚꺛꺜꺝꺞꺟꺠꺡꺢꺣꺤꺥꺦꺧꺨꺩꺪꺫꺬꺭꺮꺯꺰꺱꺲꺳꺴꺵꺶꺷꺸꺹꺺꺻꺼꺽꺾꺿껀껁껂껃껄껅껆껇껈껉껊껋껌껍껎껏껐껑껒껓껔껕껖껗께껙껚껛껜껝껞껟껠껡껢껣껤껥껦껧껨껩껪껫껬껭껮껯껰껱껲껳껴껵껶껷껸껹껺껻껼껽껾껿꼀꼁꼂꼃꼄꼅꼆꼇꼈꼉꼊꼋꼌꼍꼎꼏꼐꼑꼒꼓꼔꼕꼖꼗꼘꼙꼚꼛꼜꼝꼞꼟꼠꼡꼢꼣꼤꼥꼦꼧꼨꼩꼪꼫꼬꼭꼮꼯꼰꼱꼲꼳꼴꼵꼶꼷꼸꼹꼺꼻꼼꼽꼾꼿꽀꽁꽂꽃꽄꽅꽆꽇꽈꽉꽊꽋꽌꽍꽎꽏꽐꽑꽒꽓꽔꽕꽖꽗꽘꽙꽚꽛꽜꽝꽞꽟꽠꽡꽢꽣꽤꽥꽦꽧꽨꽩꽪꽫꽬꽭꽮꽯꽰꽱꽲꽳꽴꽵꽶꽷꽸꽹꽺꽻꽼꽽꽾꽿꾀꾁꾂꾃꾄꾅꾆꾇꾈꾉꾊꾋꾌꾍꾎꾏꾐꾑꾒꾓꾔꾕꾖꾗꾘꾙꾚꾛꾜꾝꾞꾟꾠꾡꾢꾣꾤꾥꾦꾧꾨꾩꾪꾫꾬꾭꾮꾯꾰꾱꾲꾳꾴꾵꾶꾷꾸꾹꾺꾻꾼꾽꾾꾿꿀꿁꿂꿃꿄꿅꿆꿇꿈꿉꿊꿋꿌꿍꿎꿏꿐꿑꿒꿓꿔꿕꿖꿗꿘꿙꿚꿛꿜꿝꿞꿟꿠꿡꿢꿣꿤꿥꿦꿧꿨꿩꿪꿫꿬꿭꿮꿯꿰꿱꿲꿳꿴꿵꿶꿷꿸꿹꿺꿻꿼꿽꿾꿿뀀뀁뀂뀃뀄뀅뀆뀇뀈뀉뀊뀋뀌뀍뀎뀏뀐뀑뀒뀓뀔뀕뀖뀗뀘뀙뀚뀛뀜뀝뀞뀟뀠뀡뀢뀣뀤뀥뀦뀧뀨뀩뀪뀫뀬뀭뀮뀯뀰뀱뀲뀳뀴뀵뀶뀷뀸뀹뀺뀻뀼뀽뀾뀿끀끁끂끃끄끅끆끇끈끉끊끋끌끍끎끏끐끑끒끓끔끕끖끗끘끙끚끛끜끝끞끟끠끡끢끣끤끥끦끧끨끩끪끫끬끭끮끯끰끱끲끳끴끵끶끷끸끹끺끻끼끽끾끿낀낁낂낃낄낅낆낇낈낉낊낋낌낍낎낏낐낑낒낓낔낕낖낗나낙낚낛난낝낞낟날낡낢낣낤낥낦낧남납낪낫났낭낮낯낰낱낲낳내낵낶낷낸낹낺낻낼낽낾낿냀냁냂냃냄냅냆냇냈냉냊냋냌냍냎냏냐냑냒냓냔냕냖냗냘냙냚냛냜냝냞냟냠냡냢냣냤냥냦냧냨냩냪냫냬냭냮냯냰냱냲냳냴냵냶냷냸냹냺냻냼냽냾냿넀넁넂넃넄넅넆넇너넉넊넋넌넍넎넏널넑넒넓넔넕넖넗넘넙넚넛넜넝넞넟넠넡넢넣네넥넦넧넨넩넪넫넬넭넮넯넰넱넲넳넴넵넶넷넸넹넺넻넼넽넾넿녀녁녂녃년녅녆녇녈녉녊녋녌녍녎녏념녑녒녓녔녕녖녗녘녙녚녛녜녝녞녟녠녡녢녣녤녥녦녧녨녩녪녫녬녭녮녯녰녱녲녳녴녵녶녷노녹녺녻논녽녾녿놀놁놂놃놄놅놆놇놈놉놊놋놌농놎놏놐놑높놓놔놕놖놗놘놙놚놛놜놝놞놟놠놡놢놣놤놥놦놧놨놩놪놫놬놭놮놯놰놱놲놳놴놵놶놷놸놹놺놻놼놽놾놿뇀뇁뇂뇃뇄뇅뇆뇇뇈뇉뇊뇋뇌뇍뇎뇏뇐뇑뇒뇓뇔뇕뇖뇗뇘뇙뇚뇛뇜뇝뇞뇟뇠뇡뇢뇣뇤뇥뇦뇧뇨뇩뇪뇫뇬뇭뇮뇯뇰뇱뇲뇳뇴뇵뇶뇷뇸뇹뇺뇻뇼뇽뇾뇿눀눁눂눃누눅눆눇눈눉눊눋눌눍눎눏눐눑눒눓눔눕눖눗눘눙눚눛눜눝눞눟눠눡눢눣눤눥눦눧눨눩눪눫눬눭눮눯눰눱눲눳눴눵눶눷눸눹눺눻눼눽눾눿뉀뉁뉂뉃뉄뉅뉆뉇뉈뉉뉊뉋뉌뉍뉎뉏뉐뉑뉒뉓뉔뉕뉖뉗뉘뉙뉚뉛뉜뉝뉞뉟뉠뉡뉢뉣뉤뉥뉦뉧뉨뉩뉪뉫뉬뉭뉮뉯뉰뉱뉲뉳뉴뉵뉶뉷뉸뉹뉺뉻뉼뉽뉾뉿늀늁늂늃늄늅늆늇늈늉늊늋늌늍늎늏느늑늒늓는늕늖늗늘늙늚늛늜늝늞늟늠늡늢늣늤능늦늧늨늩늪늫늬늭늮늯늰늱늲늳늴늵늶늷늸늹늺늻늼늽늾늿닀닁닂닃닄닅닆닇니닉닊닋닌닍닎닏닐닑닒닓닔닕닖닗님닙닚닛닜닝닞닟닠닡닢닣다닥닦닧단닩닪닫달닭닮닯닰닱닲닳담답닶닷닸당닺닻닼닽닾닿대댁댂댃댄댅댆댇댈댉댊댋댌댍댎댏댐댑댒댓댔댕댖댗댘댙댚댛댜댝댞댟댠댡댢댣댤댥댦댧댨댩댪댫댬댭댮댯댰댱댲댳댴댵댶댷댸댹댺댻댼댽댾댿덀덁덂덃덄덅덆덇덈덉덊덋덌덍덎덏덐덑덒덓더덕덖덗던덙덚덛덜덝덞덟덠덡덢덣덤덥덦덧덨덩덪덫덬덭덮덯데덱덲덳덴덵덶덷델덹덺덻덼덽덾덿뎀뎁뎂뎃뎄뎅뎆뎇뎈뎉뎊뎋뎌뎍뎎뎏뎐뎑뎒뎓뎔뎕뎖뎗뎘뎙뎚뎛뎜뎝뎞뎟뎠뎡뎢뎣뎤뎥뎦뎧뎨뎩뎪뎫뎬뎭뎮뎯뎰뎱뎲뎳뎴뎵뎶뎷뎸뎹뎺뎻뎼뎽뎾뎿돀돁돂돃도독돆돇돈돉돊돋돌돍돎돏돐돑돒돓돔돕돖돗돘동돚돛돜돝돞돟돠돡돢돣돤돥돦돧돨돩돪돫돬돭돮돯돰돱돲돳돴돵돶돷돸돹돺돻돼돽돾돿됀됁됂됃됄됅됆됇됈됉됊됋됌됍됎됏됐됑됒됓됔됕됖됗되됙됚됛된됝됞됟될됡됢됣됤됥됦됧됨됩됪됫됬됭됮됯됰됱됲됳됴됵됶됷됸됹됺됻됼됽됾됿둀둁둂둃둄둅둆둇둈둉둊둋둌둍둎둏두둑둒둓둔둕둖둗둘둙둚둛둜둝둞둟둠둡둢둣둤둥둦둧둨둩둪둫둬둭둮둯둰둱둲둳둴둵둶둷둸둹둺둻둼둽둾둿뒀뒁뒂뒃뒄뒅뒆뒇뒈뒉뒊뒋뒌뒍뒎뒏뒐뒑뒒뒓뒔뒕뒖뒗뒘뒙뒚뒛뒜뒝뒞뒟뒠뒡뒢뒣뒤뒥뒦뒧뒨뒩뒪뒫뒬뒭뒮뒯뒰뒱뒲뒳뒴뒵뒶뒷뒸뒹뒺뒻뒼뒽뒾뒿듀듁듂듃듄듅듆듇듈듉듊듋듌듍듎듏듐듑듒듓듔듕듖듗듘듙듚듛드득듞듟든듡듢듣들듥듦듧듨듩듪듫듬듭듮듯듰등듲듳듴듵듶듷듸듹듺듻듼듽듾듿딀딁딂딃딄딅딆딇딈딉딊딋딌딍딎딏딐딑딒딓디딕딖딗딘딙딚딛딜딝딞딟딠딡딢딣딤딥딦딧딨딩딪딫딬딭딮딯따딱딲딳딴딵딶딷딸딹딺딻딼딽딾딿땀땁땂땃땄땅땆땇땈땉땊땋때땍땎땏땐땑땒땓땔땕땖땗땘땙땚땛땜땝땞땟땠땡땢땣땤땥땦땧땨땩땪땫땬땭땮땯땰땱땲땳땴땵땶땷땸땹땺땻땼땽땾땿떀떁떂떃떄떅떆떇떈떉떊떋떌떍떎떏떐떑떒떓떔떕떖떗떘떙떚떛떜떝떞떟떠떡떢떣떤떥떦떧떨떩떪떫떬떭떮떯떰떱떲떳떴떵떶떷떸떹떺떻떼떽떾떿뗀뗁뗂뗃뗄뗅뗆뗇뗈뗉뗊뗋뗌뗍뗎뗏뗐뗑뗒뗓뗔뗕뗖뗗뗘뗙뗚뗛뗜뗝뗞뗟뗠뗡뗢뗣뗤뗥뗦뗧뗨뗩뗪뗫뗬뗭뗮뗯뗰뗱뗲뗳뗴뗵뗶뗷뗸뗹뗺뗻뗼뗽뗾뗿똀똁똂똃똄똅똆똇똈똉똊똋똌똍똎똏또똑똒똓똔똕똖똗똘똙똚똛똜똝똞똟똠똡똢똣똤똥똦똧똨똩똪똫똬똭똮똯똰똱똲똳똴똵똶똷똸똹똺똻똼똽똾똿뙀뙁뙂뙃뙄뙅뙆뙇뙈뙉뙊뙋뙌뙍뙎뙏뙐뙑뙒뙓뙔뙕뙖뙗뙘뙙뙚뙛뙜뙝뙞뙟뙠뙡뙢뙣뙤뙥뙦뙧뙨뙩뙪뙫뙬뙭뙮뙯뙰뙱뙲뙳뙴뙵뙶뙷뙸뙹뙺뙻뙼뙽뙾뙿뚀뚁뚂뚃뚄뚅뚆뚇뚈뚉뚊뚋뚌뚍뚎뚏뚐뚑뚒뚓뚔뚕뚖뚗뚘뚙뚚뚛뚜뚝뚞뚟뚠뚡뚢뚣뚤뚥뚦뚧뚨뚩뚪뚫뚬뚭뚮뚯뚰뚱뚲뚳뚴뚵뚶뚷뚸뚹뚺뚻뚼뚽뚾뚿뛀뛁뛂뛃뛄뛅뛆뛇뛈뛉뛊뛋뛌뛍뛎뛏뛐뛑뛒뛓뛔뛕뛖뛗뛘뛙뛚뛛뛜뛝뛞뛟뛠뛡뛢뛣뛤뛥뛦뛧뛨뛩뛪뛫뛬뛭뛮뛯뛰뛱뛲뛳뛴뛵뛶뛷뛸뛹뛺뛻뛼뛽뛾뛿뜀뜁뜂뜃뜄뜅뜆뜇뜈뜉뜊뜋뜌뜍뜎뜏뜐뜑뜒뜓뜔뜕뜖뜗뜘뜙뜚뜛뜜뜝뜞뜟뜠뜡뜢뜣뜤뜥뜦뜧뜨뜩뜪뜫뜬뜭뜮뜯뜰뜱뜲뜳뜴뜵뜶뜷뜸뜹뜺뜻뜼뜽뜾뜿띀띁띂띃띄띅띆띇띈띉띊띋띌띍띎띏띐띑띒띓띔띕띖띗띘띙띚띛띜띝띞띟띠띡띢띣띤띥띦띧띨띩띪띫띬띭띮띯띰띱띲띳띴띵띶띷띸띹띺띻라락띾띿란랁랂랃랄랅랆랇랈랉랊랋람랍랎랏랐랑랒랓랔랕랖랗래랙랚랛랜랝랞랟랠랡랢랣랤랥랦랧램랩랪랫랬랭랮랯랰랱랲랳랴략랶랷랸랹랺랻랼랽랾랿럀럁럂럃럄럅럆럇럈량럊럋럌럍럎럏럐럑럒럓럔럕럖럗럘럙럚럛럜럝럞럟럠럡럢럣럤럥럦럧럨럩럪럫러럭럮럯런럱럲럳럴럵럶럷럸럹럺럻럼럽럾럿렀렁렂렃렄렅렆렇레렉렊렋렌렍렎렏렐렑렒렓렔렕렖렗렘렙렚렛렜렝렞렟렠렡렢렣려력렦렧련렩렪렫렬렭렮렯렰렱렲렳렴렵렶렷렸령렺렻렼렽렾렿례롁롂롃롄롅롆롇롈롉롊롋롌롍롎롏롐롑롒롓롔롕롖롗롘롙롚롛로록롞롟론롡롢롣롤롥롦롧롨롩롪롫롬롭롮롯롰롱롲롳롴롵롶롷롸롹롺롻롼롽롾롿뢀뢁뢂뢃뢄뢅뢆뢇뢈뢉뢊뢋뢌뢍뢎뢏뢐뢑뢒뢓뢔뢕뢖뢗뢘뢙뢚뢛뢜뢝뢞뢟뢠뢡뢢뢣뢤뢥뢦뢧뢨뢩뢪뢫뢬뢭뢮뢯뢰뢱뢲뢳뢴뢵뢶뢷뢸뢹뢺뢻뢼뢽뢾뢿룀룁룂룃룄룅룆룇룈룉룊룋료룍룎룏룐룑룒룓룔룕룖룗룘룙룚룛룜룝룞룟룠룡룢룣룤룥룦룧루룩룪룫룬룭룮룯룰룱룲룳룴룵룶룷룸룹룺룻룼룽룾룿뤀뤁뤂뤃뤄뤅뤆뤇뤈뤉뤊뤋뤌뤍뤎뤏뤐뤑뤒뤓뤔뤕뤖뤗뤘뤙뤚뤛뤜뤝뤞뤟뤠뤡뤢뤣뤤뤥뤦뤧뤨뤩뤪뤫뤬뤭뤮뤯뤰뤱뤲뤳뤴뤵뤶뤷뤸뤹뤺뤻뤼뤽뤾뤿륀륁륂륃륄륅륆륇륈륉륊륋륌륍륎륏륐륑륒륓륔륕륖륗류륙륚륛륜륝륞륟률륡륢륣륤륥륦륧륨륩륪륫륬륭륮륯륰륱륲륳르륵륶륷른륹륺륻를륽륾륿릀릁릂릃름릅릆릇릈릉릊릋릌릍릎릏릐릑릒릓릔릕릖릗릘릙릚릛릜릝릞릟릠릡릢릣릤릥릦릧릨릩릪릫리릭릮릯린릱릲릳릴릵릶릷릸릹릺릻림립릾릿맀링맂맃맄맅맆맇마막맊맋만맍많맏말맑맒맓맔맕맖맗맘맙맚맛맜망맞맟맠맡맢맣매맥맦맧맨맩맪맫맬맭맮맯맰맱맲맳맴맵맶맷맸맹맺맻맼맽맾맿먀먁먂먃먄먅먆먇먈먉먊먋먌먍먎먏먐먑먒먓먔먕먖먗먘먙먚먛먜먝먞먟먠먡먢먣먤먥먦먧먨먩먪먫먬먭먮먯먰먱먲먳먴먵먶먷머먹먺먻먼먽먾먿멀멁멂멃멄멅멆멇멈멉멊멋멌멍멎멏멐멑멒멓메멕멖멗멘멙멚멛멜멝멞멟멠멡멢멣멤멥멦멧멨멩멪멫멬멭멮멯며멱멲멳면멵멶멷멸멹멺멻멼멽멾멿몀몁몂몃몄명몆몇몈몉몊몋몌몍몎몏몐몑몒몓몔몕몖몗몘몙몚몛몜몝몞몟몠몡몢몣몤몥몦몧모목몪몫몬몭몮몯몰몱몲몳몴몵몶몷몸몹몺못몼몽몾몿뫀뫁뫂뫃뫄뫅뫆뫇뫈뫉뫊뫋뫌뫍뫎뫏뫐뫑뫒뫓뫔뫕뫖뫗뫘뫙뫚뫛뫜뫝뫞뫟뫠뫡뫢뫣뫤뫥뫦뫧뫨뫩뫪뫫뫬뫭뫮뫯뫰뫱뫲뫳뫴뫵뫶뫷뫸뫹뫺뫻뫼뫽뫾뫿묀묁묂묃묄묅묆묇묈묉묊묋묌묍묎묏묐묑묒묓묔묕묖묗묘묙묚묛묜묝묞묟묠묡묢묣묤묥묦묧묨묩묪묫묬묭묮묯묰묱묲묳무묵묶묷문묹묺묻물묽묾묿뭀뭁뭂뭃뭄뭅뭆뭇뭈뭉뭊뭋뭌뭍뭎뭏뭐뭑뭒뭓뭔뭕뭖뭗뭘뭙뭚뭛뭜뭝뭞뭟뭠뭡뭢뭣뭤뭥뭦뭧뭨뭩뭪뭫뭬뭭뭮뭯뭰뭱뭲뭳뭴뭵뭶뭷뭸뭹뭺뭻뭼뭽뭾뭿뮀뮁뮂뮃뮄뮅뮆뮇뮈뮉뮊뮋뮌뮍뮎뮏뮐뮑뮒뮓뮔뮕뮖뮗뮘뮙뮚뮛뮜뮝뮞뮟뮠뮡뮢뮣뮤뮥뮦뮧뮨뮩뮪뮫뮬뮭뮮뮯뮰뮱뮲뮳뮴뮵뮶뮷뮸뮹뮺뮻뮼뮽뮾뮿므믁믂믃믄믅믆믇믈믉믊믋믌믍믎믏믐믑믒믓믔믕믖믗믘믙믚믛믜믝믞믟믠믡믢믣믤믥믦믧믨믩믪믫믬믭믮믯믰믱믲믳믴믵믶믷미믹믺믻민믽믾믿밀밁밂밃밄밅밆밇밈밉밊밋밌밍밎및밐밑밒밓바박밖밗반밙밚받발밝밞밟밠밡밢밣밤밥밦밧밨방밪밫밬밭밮밯배백밲밳밴밵밶밷밸밹밺밻밼밽밾밿뱀뱁뱂뱃뱄뱅뱆뱇뱈뱉뱊뱋뱌뱍뱎뱏뱐뱑뱒뱓뱔뱕뱖뱗뱘뱙뱚뱛뱜뱝뱞뱟뱠뱡뱢뱣뱤뱥뱦뱧뱨뱩뱪뱫뱬뱭뱮뱯뱰뱱뱲뱳뱴뱵뱶뱷뱸뱹뱺뱻뱼뱽뱾뱿벀벁벂벃버벅벆벇번벉벊벋벌벍벎벏벐벑벒벓범법벖벗벘벙벚벛벜벝벞벟베벡벢벣벤벥벦벧벨벩벪벫벬벭벮벯벰벱벲벳벴벵벶벷벸벹벺벻벼벽벾벿변볁볂볃별볅볆볇볈볉볊볋볌볍볎볏볐병볒볓볔볕볖볗볘볙볚볛볜볝볞볟볠볡볢볣볤볥볦볧볨볩볪볫볬볭볮볯볰볱볲볳보복볶볷본볹볺볻볼볽볾볿봀봁봂봃봄봅봆봇봈봉봊봋봌봍봎봏봐봑봒봓봔봕봖봗봘봙봚봛봜봝봞봟봠봡봢봣봤봥봦봧봨봩봪봫봬봭봮봯봰봱봲봳봴봵봶봷봸봹봺봻봼봽봾봿뵀뵁뵂뵃뵄뵅뵆뵇뵈뵉뵊뵋뵌뵍뵎뵏뵐뵑뵒뵓뵔뵕뵖뵗뵘뵙뵚뵛뵜뵝뵞뵟뵠뵡뵢뵣뵤뵥뵦뵧뵨뵩뵪뵫뵬뵭뵮뵯뵰뵱뵲뵳뵴뵵뵶뵷뵸뵹뵺뵻뵼뵽뵾뵿부북붂붃분붅붆붇불붉붊붋붌붍붎붏붐붑붒붓붔붕붖붗붘붙붚붛붜붝붞붟붠붡붢붣붤붥붦붧붨붩붪붫붬붭붮붯붰붱붲붳붴붵붶붷붸붹붺붻붼붽붾붿뷀뷁뷂뷃뷄뷅뷆뷇뷈뷉뷊뷋뷌뷍뷎뷏뷐뷑뷒뷓뷔뷕뷖뷗뷘뷙뷚뷛뷜뷝뷞뷟뷠뷡뷢뷣뷤뷥뷦뷧뷨뷩뷪뷫뷬뷭뷮뷯뷰뷱뷲뷳뷴뷵뷶뷷뷸뷹뷺뷻뷼뷽뷾뷿븀븁븂븃븄븅븆븇븈븉븊븋브븍븎븏븐븑븒븓블븕븖븗븘븙븚븛븜븝븞븟븠븡븢븣븤븥븦븧븨븩븪븫븬븭븮븯븰븱븲븳븴븵븶븷븸븹븺븻븼븽븾븿빀빁빂빃비빅빆빇빈빉빊빋빌빍빎빏빐빑빒빓빔빕빖빗빘빙빚빛빜빝빞빟빠빡빢빣빤빥빦빧빨빩빪빫빬빭빮빯빰빱빲빳빴빵빶빷빸빹빺빻빼빽빾빿뺀뺁뺂뺃뺄뺅뺆뺇뺈뺉뺊뺋뺌뺍뺎뺏뺐뺑뺒뺓뺔뺕뺖뺗뺘뺙뺚뺛뺜뺝뺞뺟뺠뺡뺢뺣뺤뺥뺦뺧뺨뺩뺪뺫뺬뺭뺮뺯뺰뺱뺲뺳뺴뺵뺶뺷뺸뺹뺺뺻뺼뺽뺾뺿뻀뻁뻂뻃뻄뻅뻆뻇뻈뻉뻊뻋뻌뻍뻎뻏뻐뻑뻒뻓뻔뻕뻖뻗뻘뻙뻚뻛뻜뻝뻞뻟뻠뻡뻢뻣뻤뻥뻦뻧뻨뻩뻪뻫뻬뻭뻮뻯뻰뻱뻲뻳뻴뻵뻶뻷뻸뻹뻺뻻뻼뻽뻾뻿뼀뼁뼂뼃뼄뼅뼆뼇뼈뼉뼊뼋뼌뼍뼎뼏뼐뼑뼒뼓뼔뼕뼖뼗뼘뼙뼚뼛뼜뼝뼞뼟뼠뼡뼢뼣뼤뼥뼦뼧뼨뼩뼪뼫뼬뼭뼮뼯뼰뼱뼲뼳뼴뼵뼶뼷뼸뼹뼺뼻뼼뼽뼾뼿뽀뽁뽂뽃뽄뽅뽆뽇뽈뽉뽊뽋뽌뽍뽎뽏뽐뽑뽒뽓뽔뽕뽖뽗뽘뽙뽚뽛뽜뽝뽞뽟뽠뽡뽢뽣뽤뽥뽦뽧뽨뽩뽪뽫뽬뽭뽮뽯뽰뽱뽲뽳뽴뽵뽶뽷뽸뽹뽺뽻뽼뽽뽾뽿뾀뾁뾂뾃뾄뾅뾆뾇뾈뾉뾊뾋뾌뾍뾎뾏뾐뾑뾒뾓뾔뾕뾖뾗뾘뾙뾚뾛뾜뾝뾞뾟뾠뾡뾢뾣뾤뾥뾦뾧뾨뾩뾪뾫뾬뾭뾮뾯뾰뾱뾲뾳뾴뾵뾶뾷뾸뾹뾺뾻뾼뾽뾾뾿뿀뿁뿂뿃뿄뿅뿆뿇뿈뿉뿊뿋뿌뿍뿎뿏뿐뿑뿒뿓뿔뿕뿖뿗뿘뿙뿚뿛뿜뿝뿞뿟뿠뿡뿢뿣뿤뿥뿦뿧뿨뿩뿪뿫뿬뿭뿮뿯뿰뿱뿲뿳뿴뿵뿶뿷뿸뿹뿺뿻뿼뿽뿾뿿쀀쀁쀂쀃쀄쀅쀆쀇쀈쀉쀊쀋쀌쀍쀎쀏쀐쀑쀒쀓쀔쀕쀖쀗쀘쀙쀚쀛쀜쀝쀞쀟쀠쀡쀢쀣쀤쀥쀦쀧쀨쀩쀪쀫쀬쀭쀮쀯쀰쀱쀲쀳쀴쀵쀶쀷쀸쀹쀺쀻쀼쀽쀾쀿쁀쁁쁂쁃쁄쁅쁆쁇쁈쁉쁊쁋쁌쁍쁎쁏쁐쁑쁒쁓쁔쁕쁖쁗쁘쁙쁚쁛쁜쁝쁞쁟쁠쁡쁢쁣쁤쁥쁦쁧쁨쁩쁪쁫쁬쁭쁮쁯쁰쁱쁲쁳쁴쁵쁶쁷쁸쁹쁺쁻쁼쁽쁾쁿삀삁삂삃삄삅삆삇삈삉삊삋삌삍삎삏삐삑삒삓삔삕삖삗삘삙삚삛삜삝삞삟삠삡삢삣삤삥삦삧삨삩삪삫사삭삮삯산삱삲삳살삵삶삷삸삹삺삻삼삽삾삿샀상샂샃샄샅샆샇새색샊샋샌샍샎샏샐샑샒샓샔샕샖샗샘샙샚샛샜생샞샟샠샡샢샣샤샥샦샧샨샩샪샫샬샭샮샯샰샱샲샳샴샵샶샷샸샹샺샻샼샽샾샿섀섁섂섃섄섅섆섇섈섉섊섋섌섍섎섏섐섑섒섓섔섕섖섗섘섙섚섛서석섞섟선섡섢섣설섥섦섧섨섩섪섫섬섭섮섯섰성섲섳섴섵섶섷세섹섺섻센섽섾섿셀셁셂셃셄셅셆셇셈셉셊셋셌셍셎셏셐셑셒셓셔셕셖셗션셙셚셛셜셝셞셟셠셡셢셣셤셥셦셧셨셩셪셫셬셭셮셯셰셱셲셳셴셵셶셷셸셹셺셻셼셽셾셿솀솁솂솃솄솅솆솇솈솉솊솋소속솎솏손솑솒솓솔솕솖솗솘솙솚솛솜솝솞솟솠송솢솣솤솥솦솧솨솩솪솫솬솭솮솯솰솱솲솳솴솵솶솷솸솹솺솻솼솽솾솿쇀쇁쇂쇃쇄쇅쇆쇇쇈쇉쇊쇋쇌쇍쇎쇏쇐쇑쇒쇓쇔쇕쇖쇗쇘쇙쇚쇛쇜쇝쇞쇟쇠쇡쇢쇣쇤쇥쇦쇧쇨쇩쇪쇫쇬쇭쇮쇯쇰쇱쇲쇳쇴쇵쇶쇷쇸쇹쇺쇻쇼쇽쇾쇿숀숁숂숃숄숅숆숇숈숉숊숋숌숍숎숏숐숑숒숓숔숕숖숗수숙숚숛순숝숞숟술숡숢숣숤숥숦숧숨숩숪숫숬숭숮숯숰숱숲숳숴숵숶숷숸숹숺숻숼숽숾숿쉀쉁쉂쉃쉄쉅쉆쉇쉈쉉쉊쉋쉌쉍쉎쉏쉐쉑쉒쉓쉔쉕쉖쉗쉘쉙쉚쉛쉜쉝쉞쉟쉠쉡쉢쉣쉤쉥쉦쉧쉨쉩쉪쉫쉬쉭쉮쉯쉰쉱쉲쉳쉴쉵쉶쉷쉸쉹쉺쉻쉼쉽쉾쉿슀슁슂슃슄슅슆슇슈슉슊슋슌슍슎슏슐슑슒슓슔슕슖슗슘슙슚슛슜슝슞슟슠슡슢슣스슥슦슧슨슩슪슫슬슭슮슯슰슱슲슳슴습슶슷슸승슺슻슼슽슾슿싀싁싂싃싄싅싆싇싈싉싊싋싌싍싎싏싐싑싒싓싔싕싖싗싘싙싚싛시식싞싟신싡싢싣실싥싦싧싨싩싪싫심십싮싯싰싱싲싳싴싵싶싷싸싹싺싻싼싽싾싿쌀쌁쌂쌃쌄쌅쌆쌇쌈쌉쌊쌋쌌쌍쌎쌏쌐쌑쌒쌓쌔쌕쌖쌗쌘쌙쌚쌛쌜쌝쌞쌟쌠쌡쌢쌣쌤쌥쌦쌧쌨쌩쌪쌫쌬쌭쌮쌯쌰쌱쌲쌳쌴쌵쌶쌷쌸쌹쌺쌻쌼쌽쌾쌿썀썁썂썃썄썅썆썇썈썉썊썋썌썍썎썏썐썑썒썓썔썕썖썗썘썙썚썛썜썝썞썟썠썡썢썣썤썥썦썧써썩썪썫썬썭썮썯썰썱썲썳썴썵썶썷썸썹썺썻썼썽썾썿쎀쎁쎂쎃쎄쎅쎆쎇쎈쎉쎊쎋쎌쎍쎎쎏쎐쎑쎒쎓쎔쎕쎖쎗쎘쎙쎚쎛쎜쎝쎞쎟쎠쎡쎢쎣쎤쎥쎦쎧쎨쎩쎪쎫쎬쎭쎮쎯쎰쎱쎲쎳쎴쎵쎶쎷쎸쎹쎺쎻쎼쎽쎾쎿쏀쏁쏂쏃쏄쏅쏆쏇쏈쏉쏊쏋쏌쏍쏎쏏쏐쏑쏒쏓쏔쏕쏖쏗쏘쏙쏚쏛쏜쏝쏞쏟쏠쏡쏢쏣쏤쏥쏦쏧쏨쏩쏪쏫쏬쏭쏮쏯쏰쏱쏲쏳쏴쏵쏶쏷쏸쏹쏺쏻쏼쏽쏾쏿쐀쐁쐂쐃쐄쐅쐆쐇쐈쐉쐊쐋쐌쐍쐎쐏쐐쐑쐒쐓쐔쐕쐖쐗쐘쐙쐚쐛쐜쐝쐞쐟쐠쐡쐢쐣쐤쐥쐦쐧쐨쐩쐪쐫쐬쐭쐮쐯쐰쐱쐲쐳쐴쐵쐶쐷쐸쐹쐺쐻쐼쐽쐾쐿쑀쑁쑂쑃쑄쑅쑆쑇쑈쑉쑊쑋쑌쑍쑎쑏쑐쑑쑒쑓쑔쑕쑖쑗쑘쑙쑚쑛쑜쑝쑞쑟쑠쑡쑢쑣쑤쑥쑦쑧쑨쑩쑪쑫쑬쑭쑮쑯쑰쑱쑲쑳쑴쑵쑶쑷쑸쑹쑺쑻쑼쑽쑾쑿쒀쒁쒂쒃쒄쒅쒆쒇쒈쒉쒊쒋쒌쒍쒎쒏쒐쒑쒒쒓쒔쒕쒖쒗쒘쒙쒚쒛쒜쒝쒞쒟쒠쒡쒢쒣쒤쒥쒦쒧쒨쒩쒪쒫쒬쒭쒮쒯쒰쒱쒲쒳쒴쒵쒶쒷쒸쒹쒺쒻쒼쒽쒾쒿쓀쓁쓂쓃쓄쓅쓆쓇쓈쓉쓊쓋쓌쓍쓎쓏쓐쓑쓒쓓쓔쓕쓖쓗쓘쓙쓚쓛쓜쓝쓞쓟쓠쓡쓢쓣쓤쓥쓦쓧쓨쓩쓪쓫쓬쓭쓮쓯쓰쓱쓲쓳쓴쓵쓶쓷쓸쓹쓺쓻쓼쓽쓾쓿씀씁씂씃씄씅씆씇씈씉씊씋씌씍씎씏씐씑씒씓씔씕씖씗씘씙씚씛씜씝씞씟씠씡씢씣씤씥씦씧씨씩씪씫씬씭씮씯씰씱씲씳씴씵씶씷씸씹씺씻씼씽씾씿앀앁앂앃아악앆앇안앉않앋알앍앎앏앐앑앒앓암압앖앗았앙앚앛앜앝앞앟애액앢앣앤앥앦앧앨앩앪앫앬앭앮앯앰앱앲앳앴앵앶앷앸앹앺앻야약앾앿얀얁얂얃얄얅얆얇얈얉얊얋얌얍얎얏얐양얒얓얔얕얖얗얘얙얚얛얜얝얞얟얠얡얢얣얤얥얦얧얨얩얪얫얬얭얮얯얰얱얲얳어억얶얷언얹얺얻얼얽얾얿엀엁엂엃엄업없엇었엉엊엋엌엍엎엏에엑엒엓엔엕엖엗엘엙엚엛엜엝엞엟엠엡엢엣엤엥엦엧엨엩엪엫여역엮엯연엱엲엳열엵엶엷엸엹엺엻염엽엾엿였영옂옃옄옅옆옇예옉옊옋옌옍옎옏옐옑옒옓옔옕옖옗옘옙옚옛옜옝옞옟옠옡옢옣오옥옦옧온옩옪옫올옭옮옯옰옱옲옳옴옵옶옷옸옹옺옻옼옽옾옿와왁왂왃완왅왆왇왈왉왊왋왌왍왎왏왐왑왒왓왔왕왖왗왘왙왚왛왜왝왞왟왠왡왢왣왤왥왦왧왨왩왪왫왬왭왮왯왰왱왲왳왴왵왶왷외왹왺왻왼왽왾왿욀욁욂욃욄욅욆욇욈욉욊욋욌욍욎욏욐욑욒욓요욕욖욗욘욙욚욛욜욝욞욟욠욡욢욣욤욥욦욧욨용욪욫욬욭욮욯우욱욲욳운욵욶욷울욹욺욻욼욽욾욿움웁웂웃웄웅웆웇웈웉웊웋워웍웎웏원웑웒웓월웕웖웗웘웙웚웛웜웝웞웟웠웡웢웣웤웥웦웧웨웩웪웫웬웭웮웯웰웱웲웳웴웵웶웷웸웹웺웻웼웽웾웿윀윁윂윃위윅윆윇윈윉윊윋윌윍윎윏윐윑윒윓윔윕윖윗윘윙윚윛윜윝윞윟유육윢윣윤윥윦윧율윩윪윫윬윭윮윯윰윱윲윳윴융윶윷윸윹윺윻으윽윾윿은읁읂읃을읅읆읇읈읉읊읋음읍읎읏읐응읒읓읔읕읖읗의읙읚읛읜읝읞읟읠읡읢읣읤읥읦읧읨읩읪읫읬읭읮읯읰읱읲읳이익읶읷인읹읺읻일읽읾읿잀잁잂잃임입잆잇있잉잊잋잌잍잎잏자작잒잓잔잕잖잗잘잙잚잛잜잝잞잟잠잡잢잣잤장잦잧잨잩잪잫재잭잮잯잰잱잲잳잴잵잶잷잸잹잺잻잼잽잾잿쟀쟁쟂쟃쟄쟅쟆쟇쟈쟉쟊쟋쟌쟍쟎쟏쟐쟑쟒쟓쟔쟕쟖쟗쟘쟙쟚쟛쟜쟝쟞쟟쟠쟡쟢쟣쟤쟥쟦쟧쟨쟩쟪쟫쟬쟭쟮쟯쟰쟱쟲쟳쟴쟵쟶쟷쟸쟹쟺쟻쟼쟽쟾쟿저적젂젃전젅젆젇절젉젊젋젌젍젎젏점접젒젓젔정젖젗젘젙젚젛제젝젞젟젠젡젢젣젤젥젦젧젨젩젪젫젬젭젮젯젰젱젲젳젴젵젶젷져젹젺젻젼젽젾젿졀졁졂졃졄졅졆졇졈졉졊졋졌졍졎졏졐졑졒졓졔졕졖졗졘졙졚졛졜졝졞졟졠졡졢졣졤졥졦졧졨졩졪졫졬졭졮졯조족졲졳존졵졶졷졸졹졺졻졼졽졾졿좀좁좂좃좄종좆좇좈좉좊좋좌좍좎좏좐좑좒좓좔좕좖좗좘좙좚좛좜좝좞좟좠좡좢좣좤좥좦좧좨좩좪좫좬좭좮좯좰좱좲좳좴좵좶좷좸좹좺좻좼좽좾좿죀죁죂죃죄죅죆죇죈죉죊죋죌죍죎죏죐죑죒죓죔죕죖죗죘죙죚죛죜죝죞죟죠죡죢죣죤죥죦죧죨죩죪죫죬죭죮죯죰죱죲죳죴죵죶죷죸죹죺죻주죽죾죿준줁줂줃줄줅줆줇줈줉줊줋줌줍줎줏줐중줒줓줔줕줖줗줘줙줚줛줜줝줞줟줠줡줢줣줤줥줦줧줨줩줪줫줬줭줮줯줰줱줲줳줴줵줶줷줸줹줺줻줼줽줾줿쥀쥁쥂쥃쥄쥅쥆쥇쥈쥉쥊쥋쥌쥍쥎쥏쥐쥑쥒쥓쥔쥕쥖쥗쥘쥙쥚쥛쥜쥝쥞쥟쥠쥡쥢쥣쥤쥥쥦쥧쥨쥩쥪쥫쥬쥭쥮쥯쥰쥱쥲쥳쥴쥵쥶쥷쥸쥹쥺쥻쥼쥽쥾쥿즀즁즂즃즄즅즆즇즈즉즊즋즌즍즎즏즐즑즒즓즔즕즖즗즘즙즚즛즜증즞즟즠즡즢즣즤즥즦즧즨즩즪즫즬즭즮즯즰즱즲즳즴즵즶즷즸즹즺즻즼즽즾즿지직짂짃진짅짆짇질짉짊짋짌짍짎짏짐집짒짓짔징짖짗짘짙짚짛짜짝짞짟짠짡짢짣짤짥짦짧짨짩짪짫짬짭짮짯짰짱짲짳짴짵짶짷째짹짺짻짼짽짾짿쨀쨁쨂쨃쨄쨅쨆쨇쨈쨉쨊쨋쨌쨍쨎쨏쨐쨑쨒쨓쨔쨕쨖쨗쨘쨙쨚쨛쨜쨝쨞쨟쨠쨡쨢쨣쨤쨥쨦쨧쨨쨩쨪쨫쨬쨭쨮쨯쨰쨱쨲쨳쨴쨵쨶쨷쨸쨹쨺쨻쨼쨽쨾쨿쩀쩁쩂쩃쩄쩅쩆쩇쩈쩉쩊쩋쩌쩍쩎쩏쩐쩑쩒쩓쩔쩕쩖쩗쩘쩙쩚쩛쩜쩝쩞쩟쩠쩡쩢쩣쩤쩥쩦쩧쩨쩩쩪쩫쩬쩭쩮쩯쩰쩱쩲쩳쩴쩵쩶쩷쩸쩹쩺쩻쩼쩽쩾쩿쪀쪁쪂쪃쪄쪅쪆쪇쪈쪉쪊쪋쪌쪍쪎쪏쪐쪑쪒쪓쪔쪕쪖쪗쪘쪙쪚쪛쪜쪝쪞쪟쪠쪡쪢쪣쪤쪥쪦쪧쪨쪩쪪쪫쪬쪭쪮쪯쪰쪱쪲쪳쪴쪵쪶쪷쪸쪹쪺쪻쪼쪽쪾쪿쫀쫁쫂쫃쫄쫅쫆쫇쫈쫉쫊쫋쫌쫍쫎쫏쫐쫑쫒쫓쫔쫕쫖쫗쫘쫙쫚쫛쫜쫝쫞쫟쫠쫡쫢쫣쫤쫥쫦쫧쫨쫩쫪쫫쫬쫭쫮쫯쫰쫱쫲쫳쫴쫵쫶쫷쫸쫹쫺쫻쫼쫽쫾쫿쬀쬁쬂쬃쬄쬅쬆쬇쬈쬉쬊쬋쬌쬍쬎쬏쬐쬑쬒쬓쬔쬕쬖쬗쬘쬙쬚쬛쬜쬝쬞쬟쬠쬡쬢쬣쬤쬥쬦쬧쬨쬩쬪쬫쬬쬭쬮쬯쬰쬱쬲쬳쬴쬵쬶쬷쬸쬹쬺쬻쬼쬽쬾쬿쭀쭁쭂쭃쭄쭅쭆쭇쭈쭉쭊쭋쭌쭍쭎쭏쭐쭑쭒쭓쭔쭕쭖쭗쭘쭙쭚쭛쭜쭝쭞쭟쭠쭡쭢쭣쭤쭥쭦쭧쭨쭩쭪쭫쭬쭭쭮쭯쭰쭱쭲쭳쭴쭵쭶쭷쭸쭹쭺쭻쭼쭽쭾쭿쮀쮁쮂쮃쮄쮅쮆쮇쮈쮉쮊쮋쮌쮍쮎쮏쮐쮑쮒쮓쮔쮕쮖쮗쮘쮙쮚쮛쮜쮝쮞쮟쮠쮡쮢쮣쮤쮥쮦쮧쮨쮩쮪쮫쮬쮭쮮쮯쮰쮱쮲쮳쮴쮵쮶쮷쮸쮹쮺쮻쮼쮽쮾쮿쯀쯁쯂쯃쯄쯅쯆쯇쯈쯉쯊쯋쯌쯍쯎쯏쯐쯑쯒쯓쯔쯕쯖쯗쯘쯙쯚쯛쯜쯝쯞쯟쯠쯡쯢쯣쯤쯥쯦쯧쯨쯩쯪쯫쯬쯭쯮쯯쯰쯱쯲쯳쯴쯵쯶쯷쯸쯹쯺쯻쯼쯽쯾쯿찀찁찂찃찄찅찆찇찈찉찊찋찌찍찎찏찐찑찒찓찔찕찖찗찘찙찚찛찜찝찞찟찠찡찢찣찤찥찦찧차착찪찫찬찭찮찯찰찱찲찳찴찵찶찷참찹찺찻찼창찾찿챀챁챂챃채책챆챇챈챉챊챋챌챍챎챏챐챑챒챓챔챕챖챗챘챙챚챛챜챝챞챟챠챡챢챣챤챥챦챧챨챩챪챫챬챭챮챯챰챱챲챳챴챵챶챷챸챹챺챻챼챽챾챿첀첁첂첃첄첅첆첇첈첉첊첋첌첍첎첏첐첑첒첓첔첕첖첗처척첚첛천첝첞첟철첡첢첣첤첥첦첧첨첩첪첫첬청첮첯첰첱첲첳체첵첶첷첸첹첺첻첼첽첾첿쳀쳁쳂쳃쳄쳅쳆쳇쳈쳉쳊쳋쳌쳍쳎쳏쳐쳑쳒쳓쳔쳕쳖쳗쳘쳙쳚쳛쳜쳝쳞쳟쳠쳡쳢쳣쳤쳥쳦쳧쳨쳩쳪쳫쳬쳭쳮쳯쳰쳱쳲쳳쳴쳵쳶쳷쳸쳹쳺쳻쳼쳽쳾쳿촀촁촂촃촄촅촆촇초촉촊촋촌촍촎촏촐촑촒촓촔촕촖촗촘촙촚촛촜총촞촟촠촡촢촣촤촥촦촧촨촩촪촫촬촭촮촯촰촱촲촳촴촵촶촷촸촹촺촻촼촽촾촿쵀쵁쵂쵃쵄쵅쵆쵇쵈쵉쵊쵋쵌쵍쵎쵏쵐쵑쵒쵓쵔쵕쵖쵗쵘쵙쵚쵛최쵝쵞쵟쵠쵡쵢쵣쵤쵥쵦쵧쵨쵩쵪쵫쵬쵭쵮쵯쵰쵱쵲쵳쵴쵵쵶쵷쵸쵹쵺쵻쵼쵽쵾쵿춀춁춂춃춄춅춆춇춈춉춊춋춌춍춎춏춐춑춒춓추축춖춗춘춙춚춛출춝춞춟춠춡춢춣춤춥춦춧춨충춪춫춬춭춮춯춰춱춲춳춴춵춶춷춸춹춺춻춼춽춾춿췀췁췂췃췄췅췆췇췈췉췊췋췌췍췎췏췐췑췒췓췔췕췖췗췘췙췚췛췜췝췞췟췠췡췢췣췤췥췦췧취췩췪췫췬췭췮췯췰췱췲췳췴췵췶췷췸췹췺췻췼췽췾췿츀츁츂츃츄츅츆츇츈츉츊츋츌츍츎츏츐츑츒츓츔츕츖츗츘츙츚츛츜츝츞츟츠측츢츣츤츥츦츧츨츩츪츫츬츭츮츯츰츱츲츳츴층츶츷츸츹츺츻츼츽츾츿칀칁칂칃칄칅칆칇칈칉칊칋칌칍칎칏칐칑칒칓칔칕칖칗치칙칚칛친칝칞칟칠칡칢칣칤칥칦칧침칩칪칫칬칭칮칯칰칱칲칳카칵칶칷칸칹칺칻칼칽칾칿캀캁캂캃캄캅캆캇캈캉캊캋캌캍캎캏캐캑캒캓캔캕캖캗캘캙캚캛캜캝캞캟캠캡캢캣캤캥캦캧캨캩캪캫캬캭캮캯캰캱캲캳캴캵캶캷캸캹캺캻캼캽캾캿컀컁컂컃컄컅컆컇컈컉컊컋컌컍컎컏컐컑컒컓컔컕컖컗컘컙컚컛컜컝컞컟컠컡컢컣커컥컦컧컨컩컪컫컬컭컮컯컰컱컲컳컴컵컶컷컸컹컺컻컼컽컾컿케켁켂켃켄켅켆켇켈켉켊켋켌켍켎켏켐켑켒켓켔켕켖켗켘켙켚켛켜켝켞켟켠켡켢켣켤켥켦켧켨켩켪켫켬켭켮켯켰켱켲켳켴켵켶켷켸켹켺켻켼켽켾켿콀콁콂콃콄콅콆콇콈콉콊콋콌콍콎콏콐콑콒콓코콕콖콗콘콙콚콛콜콝콞콟콠콡콢콣콤콥콦콧콨콩콪콫콬콭콮콯콰콱콲콳콴콵콶콷콸콹콺콻콼콽콾콿쾀쾁쾂쾃쾄쾅쾆쾇쾈쾉쾊쾋쾌쾍쾎쾏쾐쾑쾒쾓쾔쾕쾖쾗쾘쾙쾚쾛쾜쾝쾞쾟쾠쾡쾢쾣쾤쾥쾦쾧쾨쾩쾪쾫쾬쾭쾮쾯쾰쾱쾲쾳쾴쾵쾶쾷쾸쾹쾺쾻쾼쾽쾾쾿쿀쿁쿂쿃쿄쿅쿆쿇쿈쿉쿊쿋쿌쿍쿎쿏쿐쿑쿒쿓쿔쿕쿖쿗쿘쿙쿚쿛쿜쿝쿞쿟쿠쿡쿢쿣쿤쿥쿦쿧쿨쿩쿪쿫쿬쿭쿮쿯쿰쿱쿲쿳쿴쿵쿶쿷쿸쿹쿺쿻쿼쿽쿾쿿퀀퀁퀂퀃퀄퀅퀆퀇퀈퀉퀊퀋퀌퀍퀎퀏퀐퀑퀒퀓퀔퀕퀖퀗퀘퀙퀚퀛퀜퀝퀞퀟퀠퀡퀢퀣퀤퀥퀦퀧퀨퀩퀪퀫퀬퀭퀮퀯퀰퀱퀲퀳퀴퀵퀶퀷퀸퀹퀺퀻퀼퀽퀾퀿큀큁큂큃큄큅큆큇큈큉큊큋큌큍큎큏큐큑큒큓큔큕큖큗큘큙큚큛큜큝큞큟큠큡큢큣큤큥큦큧큨큩큪큫크큭큮큯큰큱큲큳클큵큶큷큸큹큺큻큼큽큾큿킀킁킂킃킄킅킆킇킈킉킊킋킌킍킎킏킐킑킒킓킔킕킖킗킘킙킚킛킜킝킞킟킠킡킢킣키킥킦킧킨킩킪킫킬킭킮킯킰킱킲킳킴킵킶킷킸킹킺킻킼킽킾킿타탁탂탃탄탅탆탇탈탉탊탋탌탍탎탏탐탑탒탓탔탕탖탗탘탙탚탛태택탞탟탠탡탢탣탤탥탦탧탨탩탪탫탬탭탮탯탰탱탲탳탴탵탶탷탸탹탺탻탼탽탾탿턀턁턂턃턄턅턆턇턈턉턊턋턌턍턎턏턐턑턒턓턔턕턖턗턘턙턚턛턜턝턞턟턠턡턢턣턤턥턦턧턨턩턪턫턬턭턮턯터턱턲턳턴턵턶턷털턹턺턻턼턽턾턿텀텁텂텃텄텅텆텇텈텉텊텋테텍텎텏텐텑텒텓텔텕텖텗텘텙텚텛템텝텞텟텠텡텢텣텤텥텦텧텨텩텪텫텬텭텮텯텰텱텲텳텴텵텶텷텸텹텺텻텼텽텾텿톀톁톂톃톄톅톆톇톈톉톊톋톌톍톎톏톐톑톒톓톔톕톖톗톘톙톚톛톜톝톞톟토톡톢톣톤톥톦톧톨톩톪톫톬톭톮톯톰톱톲톳톴통톶톷톸톹톺톻톼톽톾톿퇀퇁퇂퇃퇄퇅퇆퇇퇈퇉퇊퇋퇌퇍퇎퇏퇐퇑퇒퇓퇔퇕퇖퇗퇘퇙퇚퇛퇜퇝퇞퇟퇠퇡퇢퇣퇤퇥퇦퇧퇨퇩퇪퇫퇬퇭퇮퇯퇰퇱퇲퇳퇴퇵퇶퇷퇸퇹퇺퇻퇼퇽퇾퇿툀툁툂툃툄툅툆툇툈툉툊툋툌툍툎툏툐툑툒툓툔툕툖툗툘툙툚툛툜툝툞툟툠툡툢툣툤툥툦툧툨툩툪툫투툭툮툯툰툱툲툳툴툵툶툷툸툹툺툻툼툽툾툿퉀퉁퉂퉃퉄퉅퉆퉇퉈퉉퉊퉋퉌퉍퉎퉏퉐퉑퉒퉓퉔퉕퉖퉗퉘퉙퉚퉛퉜퉝퉞퉟퉠퉡퉢퉣퉤퉥퉦퉧퉨퉩퉪퉫퉬퉭퉮퉯퉰퉱퉲퉳퉴퉵퉶퉷퉸퉹퉺퉻퉼퉽퉾퉿튀튁튂튃튄튅튆튇튈튉튊튋튌튍튎튏튐튑튒튓튔튕튖튗튘튙튚튛튜튝튞튟튠튡튢튣튤튥튦튧튨튩튪튫튬튭튮튯튰튱튲튳튴튵튶튷트특튺튻튼튽튾튿틀틁틂틃틄틅틆틇틈틉틊틋틌틍틎틏틐틑틒틓틔틕틖틗틘틙틚틛틜틝틞틟틠틡틢틣틤틥틦틧틨틩틪틫틬틭틮틯티틱틲틳틴틵틶틷틸틹틺틻틼틽틾틿팀팁팂팃팄팅팆팇팈팉팊팋파팍팎팏판팑팒팓팔팕팖팗팘팙팚팛팜팝팞팟팠팡팢팣팤팥팦팧패팩팪팫팬팭팮팯팰팱팲팳팴팵팶팷팸팹팺팻팼팽팾팿퍀퍁퍂퍃퍄퍅퍆퍇퍈퍉퍊퍋퍌퍍퍎퍏퍐퍑퍒퍓퍔퍕퍖퍗퍘퍙퍚퍛퍜퍝퍞퍟퍠퍡퍢퍣퍤퍥퍦퍧퍨퍩퍪퍫퍬퍭퍮퍯퍰퍱퍲퍳퍴퍵퍶퍷퍸퍹퍺퍻퍼퍽퍾퍿펀펁펂펃펄펅펆펇펈펉펊펋펌펍펎펏펐펑펒펓펔펕펖펗페펙펚펛펜펝펞펟펠펡펢펣펤펥펦펧펨펩펪펫펬펭펮펯펰펱펲펳펴펵펶펷편펹펺펻펼펽펾펿폀폁폂폃폄폅폆폇폈평폊폋폌폍폎폏폐폑폒폓폔폕폖폗폘폙폚폛폜폝폞폟폠폡폢폣폤폥폦폧폨폩폪폫포폭폮폯폰폱폲폳폴폵폶폷폸폹폺폻폼폽폾폿퐀퐁퐂퐃퐄퐅퐆퐇퐈퐉퐊퐋퐌퐍퐎퐏퐐퐑퐒퐓퐔퐕퐖퐗퐘퐙퐚퐛퐜퐝퐞퐟퐠퐡퐢퐣퐤퐥퐦퐧퐨퐩퐪퐫퐬퐭퐮퐯퐰퐱퐲퐳퐴퐵퐶퐷퐸퐹퐺퐻퐼퐽퐾퐿푀푁푂푃푄푅푆푇푈푉푊푋푌푍푎푏푐푑푒푓푔푕푖푗푘푙푚푛표푝푞푟푠푡푢푣푤푥푦푧푨푩푪푫푬푭푮푯푰푱푲푳푴푵푶푷푸푹푺푻푼푽푾푿풀풁풂풃풄풅풆풇품풉풊풋풌풍풎풏풐풑풒풓풔풕풖풗풘풙풚풛풜풝풞풟풠풡풢풣풤풥풦풧풨풩풪풫풬풭풮풯풰풱풲풳풴풵풶풷풸풹풺풻풼풽풾풿퓀퓁퓂퓃퓄퓅퓆퓇퓈퓉퓊퓋퓌퓍퓎퓏퓐퓑퓒퓓퓔퓕퓖퓗퓘퓙퓚퓛퓜퓝퓞퓟퓠퓡퓢퓣퓤퓥퓦퓧퓨퓩퓪퓫퓬퓭퓮퓯퓰퓱퓲퓳퓴퓵퓶퓷퓸퓹퓺퓻퓼퓽퓾퓿픀픁픂픃프픅픆픇픈픉픊픋플픍픎픏픐픑픒픓픔픕픖픗픘픙픚픛픜픝픞픟픠픡픢픣픤픥픦픧픨픩픪픫픬픭픮픯픰픱픲픳픴픵픶픷픸픹픺픻피픽픾픿핀핁핂핃필핅핆핇핈핉핊핋핌핍핎핏핐핑핒핓핔핕핖핗하학핚핛한핝핞핟할핡핢핣핤핥핦핧함합핪핫핬항핮핯핰핱핲핳해핵핶핷핸핹핺핻핼핽핾핿햀햁햂햃햄햅햆햇했행햊햋햌햍햎햏햐햑햒햓햔햕햖햗햘햙햚햛햜햝햞햟햠햡햢햣햤향햦햧햨햩햪햫햬햭햮햯햰햱햲햳햴햵햶햷햸햹햺햻햼햽햾햿헀헁헂헃헄헅헆헇허헉헊헋헌헍헎헏헐헑헒헓헔헕헖헗험헙헚헛헜헝헞헟헠헡헢헣헤헥헦헧헨헩헪헫헬헭헮헯헰헱헲헳헴헵헶헷헸헹헺헻헼헽헾헿혀혁혂혃현혅혆혇혈혉혊혋혌혍혎혏혐협혒혓혔형혖혗혘혙혚혛혜혝혞혟혠혡혢혣혤혥혦혧혨혩혪혫혬혭혮혯혰혱혲혳혴혵혶혷호혹혺혻혼혽혾혿홀홁홂홃홄홅홆홇홈홉홊홋홌홍홎홏홐홑홒홓화확홖홗환홙홚홛활홝홞홟홠홡홢홣홤홥홦홧홨황홪홫홬홭홮홯홰홱홲홳홴홵홶홷홸홹홺홻홼홽홾홿횀횁횂횃횄횅횆횇횈횉횊횋회획횎횏횐횑횒횓횔횕횖횗횘횙횚횛횜횝횞횟횠횡횢횣횤횥횦횧효횩횪횫횬횭횮횯횰횱횲횳횴횵횶횷횸횹횺횻횼횽횾횿훀훁훂훃후훅훆훇훈훉훊훋훌훍훎훏훐훑훒훓훔훕훖훗훘훙훚훛훜훝훞훟훠훡훢훣훤훥훦훧훨훩훪훫훬훭훮훯훰훱훲훳훴훵훶훷훸훹훺훻훼훽훾훿휀휁휂휃휄휅휆휇휈휉휊휋휌휍휎휏휐휑휒휓휔휕휖휗휘휙휚휛휜휝휞휟휠휡휢휣휤휥휦휧휨휩휪휫휬휭휮휯휰휱휲휳휴휵휶휷휸휹휺휻휼휽휾휿흀흁흂흃흄흅흆흇흈흉흊흋흌흍흎흏흐흑흒흓흔흕흖흗흘흙흚흛흜흝흞흟흠흡흢흣흤흥흦흧흨흩흪흫희흭흮흯흰흱흲흳흴흵흶흷흸흹흺흻흼흽흾흿힀힁힂힃힄힅힆힇히힉힊힋힌힍힎힏힐힑힒힓힔힕힖힗힘힙힚힛힜힝힞힟힠힡힢힣`
var enphoc = `ɑʌɔɒəɜɪʊæɪɪɒɪɪəəʊəəʊʊθʃʃðʒʒŋǀ` //english phonetic char
var cnpy = `àīóùéüöüàǚéāīōàì`
var chsps string = "　"
var gkc string = "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΡΤΥΦΧΨΩαβγδεζηθικλμνξοπρςστυφχψωϕϵ∏∑" //greek chars
var enchars string = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
var enpt string = "~`!@#$%^&*()_+-={}|[]\\:\";'<>?,./'"                               //english punct string
var enptrs string = "`\t\r\n" + `~!@\#\$%\^\&\*\(\)_\+\-=\{\}\|\[\]\\:";'<>\?,\./' `  //english punct regex string
var enptnsrs string = "`\t\r\n" + `~!@\#\$%\^\&\*\(\)_\+\-=\{\}\|\[\]\\:";'<>\?,\./'` //english punct without space regex string
var enptnsdrs string = "`\t\r\n" + `~!@\#\$%\^\&\*\(\)_\+=\{\}\|\[\]\\:";'<>\?,\./'`  //english punct without space dash regex string
var ensps string = " \r\n\t"
var digits string = "0123456789"
var tunits string = "℃℉"
var cncm = make(map[rune]bool)
var tmre = regexp.MustCompile("\\d{4}[-/\\\\]\\d{2}[-/\\\\]\\d{2}[ T]\\d{2}:\\d{2}(:\\d{2}([.][0-9]+)?)?")
var numre = regexp.MustCompile("[\\-]?[0-9]+([.][0-9]+)?([eE][\\-]?[0-9]+)?")
var pire = regexp.MustCompile("^[0-9]+$")
var nire = regexp.MustCompile("^[\\-]?[0-9]+$")
var ire = regexp.MustCompile("^[+\\-]?[0-9]+$")
var ststmaxmodtmre = regexp.MustCompile("^v[0-9]+$|.*[.]zip$|.*[.]tar.gz$|.*[.]exe$|^[a-zA-Z0-9_\\-]+$")
var uniletter = enchars + cnc
var uniletterre = regexp.MustCompile("[" + enchars + cnc + "]")
var uniletterdigitre = regexp.MustCompile("[" + enchars + cnc + digits + "]")
var uninamere = regexp.MustCompile("[" + enchars + cnc + digits + "_]+")
var symre = regexp.MustCompile("([ \t]+|[\r\n]+|[`][^`]*[`]|{|}|[\\[]|[\\]]|[(]|[)]|[\\+]|[-]|[*]|[*][*]|[/]|[%]|&|[|]|~|^|<<|>>|&^|[+]=|-=||[*]=|/=|%=|&=|[|]=|^=|<<=|>>=|&^=|&&|[|][|]|[+][+]|[-][-]|==|<|>|=|!||!=|<=|>=|:=|...|,|.|;|:|[?]|#)")
var psr = regexp.MustCompile("[/\\\\]+") //path seporate regex
var epsr = regexp.MustCompile("[:;]+")   //env path seporate regex
var domainexts = map[string]bool{"aaa": true, "aarp": true, "abb": true, "abbott": true, "abbvie": true, "abc": true, "able": true, "abogado": true, "abudhabi": true, "ac": true, "academy": true, "accenture": true, "accountant": true, "accountants": true, "aco": true, "actor": true, "ad": true, "ads": true, "adult": true, "ae": true, "aeg": true, "aero": true, "aetna": true, "af": true, "afl": true, "africa": true, "ag": true, "agakhan": true, "agency": true, "ai": true, "aig": true, "airbus": true, "airforce": true, "airtel": true, "akdn": true, "al": true, "alibaba": true, "alipay": true, "allfinanz": true, "allstate": true, "ally": true, "alsace": true, "alstom": true, "am": true, "amazon": true, "americanexpress": true, "americanfamily": true, "amex": true, "amfam": true, "amica": true, "amsterdam": true, "analytics": true, "android": true, "anquan": true, "anz": true, "ao": true, "aol": true, "apartments": true, "app": true, "apple": true, "aq": true, "aquarelle": true, "ar": true, "arab": true, "aramco": true, "archi": true, "army": true, "arpa": true, "art": true, "arte": true, "as": true, "asda": true, "asia": true, "associates": true, "at": true, "athleta": true, "attorney": true, "au": true, "auction": true, "audi": true, "audible": true, "audio": true, "auspost": true, "author": true, "auto": true, "autos": true, "aw": true, "aws": true, "ax": true, "axa": true, "az": true, "azure": true, "ba": true, "baby": true, "baidu": true, "banamex": true, "band": true, "bank": true, "bar": true, "barcelona": true, "barclaycard": true, "barclays": true, "barefoot": true, "bargains": true, "baseball": true, "basketball": true, "bauhaus": true, "bayern": true, "bb": true, "bbc": true, "bbt": true, "bbva": true, "bcg": true, "bcn": true, "bd": true, "be": true, "beats": true, "beauty": true, "beer": true, "berlin": true, "best": true, "bestbuy": true, "bet": true, "bf": true, "bg": true, "bh": true, "bharti": true, "bi": true, "bible": true, "bid": true, "bike": true, "bing": true, "bingo": true, "bio": true, "biz": true, "bj": true, "black": true, "blackfriday": true, "blockbuster": true, "blog": true, "bloomberg": true, "blue": true, "bm": true, "bms": true, "bmw": true, "bn": true, "bnpparibas": true, "bo": true, "boats": true, "boehringer": true, "bofa": true, "bom": true, "bond": true, "boo": true, "book": true, "booking": true, "bosch": true, "bostik": true, "boston": true, "bot": true, "boutique": true, "box": true, "br": true, "bradesco": true, "bridgestone": true, "broadway": true, "broker": true, "brother": true, "brussels": true, "bs": true, "bt": true, "build": true, "builders": true, "business": true, "buy": true, "buzz": true, "bv": true, "bw": true, "by": true, "bz": true, "bzh": true, "ca": true, "cab": true, "cafe": true, "cal": true, "call": true, "calvinklein": true, "cam": true, "camera": true, "camp": true, "canon": true, "capetown": true, "capital": true, "capitalone": true, "car": true, "caravan": true, "cards": true, "care": true, "career": true, "careers": true, "cars": true, "casa": true, "case": true, "cash": true, "casino": true, "cat": true, "catering": true, "catholic": true, "cba": true, "cbn": true, "cbre": true, "cc": true, "cd": true, "center": true, "ceo": true, "cern": true, "cf": true, "cfa": true, "cfd": true, "cg": true, "ch": true, "chanel": true, "channel": true, "charity": true, "chase": true, "chat": true, "cheap": true, "chintai": true, "christmas": true, "chrome": true, "church": true, "ci": true, "cipriani": true, "circle": true, "cisco": true, "citadel": true, "citi": true, "citic": true, "city": true, "ck": true, "cl": true, "claims": true, "cleaning": true, "click": true, "clinic": true, "clinique": true, "clothing": true, "cloud": true, "club": true, "clubmed": true, "cm": true, "cn": true, "co": true, "coach": true, "codes": true, "coffee": true, "college": true, "cologne": true, "com": true, "commbank": true, "community": true, "company": true, "compare": true, "computer": true, "comsec": true, "condos": true, "construction": true, "consulting": true, "contact": true, "contractors": true, "cooking": true, "cool": true, "coop": true, "corsica": true, "country": true, "coupon": true, "coupons": true, "courses": true, "cpa": true, "cr": true, "credit": true, "creditcard": true, "creditunion": true, "cricket": true, "crown": true, "crs": true, "cruise": true, "cruises": true, "cu": true, "cuisinella": true, "cv": true, "cw": true, "cx": true, "cy": true, "cymru": true, "cyou": true, "cz": true, "dad": true, "dance": true, "data": true, "date": true, "dating": true, "datsun": true, "day": true, "dclk": true, "dds": true, "de": true, "deal": true, "dealer": true, "deals": true, "degree": true, "delivery": true, "dell": true, "deloitte": true, "delta": true, "democrat": true, "dental": true, "dentist": true, "desi": true, "design": true, "dev": true, "dhl": true, "diamonds": true, "diet": true, "digital": true, "direct": true, "directory": true, "discount": true, "discover": true, "dish": true, "diy": true, "dj": true, "dk": true, "dm": true, "dnp": true, "do": true, "docs": true, "doctor": true, "dog": true, "domains": true, "dot": true, "download": true, "drive": true, "dtv": true, "dubai": true, "dupont": true, "durban": true, "dvag": true, "dvr": true, "dz": true, "earth": true, "eat": true, "ec": true, "eco": true, "edeka": true, "edu": true, "education": true, "ee": true, "eg": true, "email": true, "emerck": true, "energy": true, "engineer": true, "engineering": true, "enterprises": true, "epson": true, "equipment": true, "er": true, "ericsson": true, "erni": true, "es": true, "esq": true, "estate": true, "et": true, "eu": true, "eurovision": true, "eus": true, "events": true, "exchange": true, "expert": true, "exposed": true, "express": true, "extraspace": true, "fage": true, "fail": true, "fairwinds": true, "faith": true, "family": true, "fan": true, "fans": true, "farm": true, "farmers": true, "fashion": true, "fast": true, "fedex": true, "feedback": true, "ferrari": true, "ferrero": true, "fi": true, "fidelity": true, "fido": true, "film": true, "final": true, "finance": true, "financial": true, "fire": true, "firestone": true, "firmdale": true, "fish": true, "fishing": true, "fit": true, "fitness": true, "fj": true, "fk": true, "flickr": true, "flights": true, "flir": true, "florist": true, "flowers": true, "fly": true, "fm": true, "fo": true, "foo": true, "food": true, "football": true, "ford": true, "forex": true, "forsale": true, "forum": true, "foundation": true, "fox": true, "fr": true, "free": true, "fresenius": true, "frl": true, "frogans": true, "frontier": true, "ftr": true, "fujitsu": true, "fun": true, "fund": true, "furniture": true, "futbol": true, "fyi": true, "ga": true, "gal": true, "gallery": true, "gallo": true, "gallup": true, "game": true, "games": true, "gap": true, "garden": true, "gay": true, "gb": true, "gbiz": true, "gd": true, "gdn": true, "ge": true, "gea": true, "gent": true, "genting": true, "george": true, "gf": true, "gg": true, "ggee": true, "gh": true, "gi": true, "gift": true, "gifts": true, "gives": true, "giving": true, "gl": true, "glass": true, "gle": true, "global": true, "globo": true, "gm": true, "gmail": true, "gmbh": true, "gmo": true, "gmx": true, "gn": true, "godaddy": true, "gold": true, "goldpoint": true, "golf": true, "goodyear": true, "goog": true, "google": true, "gop": true, "got": true, "gov": true, "gp": true, "gq": true, "gr": true, "grainger": true, "graphics": true, "gratis": true, "green": true, "gripe": true, "grocery": true, "group": true, "gs": true, "gt": true, "gu": true, "gucci": true, "guge": true, "guide": true, "guitars": true, "guru": true, "gw": true, "gy": true, "hair": true, "hamburg": true, "hangout": true, "haus": true, "hbo": true, "hdfc": true, "hdfcbank": true, "health": true, "healthcare": true, "help": true, "helsinki": true, "here": true, "hermes": true, "hiphop": true, "hisamitsu": true, "hitachi": true, "hiv": true, "hk": true, "hkt": true, "hm": true, "hn": true, "hockey": true, "holdings": true, "holiday": true, "homedepot": true, "homegoods": true, "homes": true, "homesense": true, "honda": true, "horse": true, "hospital": true, "host": true, "hosting": true, "hot": true, "hotels": true, "hotmail": true, "house": true, "how": true, "hr": true, "hsbc": true, "ht": true, "hu": true, "hughes": true, "hyatt": true, "hyundai": true, "ibm": true, "icbc": true, "ice": true, "icu": true, "id": true, "ie": true, "ieee": true, "ifm": true, "ikano": true, "il": true, "im": true, "imamat": true, "imdb": true, "immo": true, "immobilien": true, "in": true, "inc": true, "industries": true, "infiniti": true, "info": true, "ing": true, "ink": true, "institute": true, "insurance": true, "insure": true, "int": true, "international": true, "intuit": true, "investments": true, "io": true, "ipiranga": true, "iq": true, "ir": true, "irish": true, "is": true, "ismaili": true, "ist": true, "istanbul": true, "it": true, "itau": true, "itv": true, "jaguar": true, "java": true, "jcb": true, "je": true, "jeep": true, "jetzt": true, "jewelry": true, "jio": true, "jll": true, "jm": true, "jmp": true, "jnj": true, "jo": true, "jobs": true, "joburg": true, "jot": true, "joy": true, "jp": true, "jpmorgan": true, "jprs": true, "juegos": true, "juniper": true, "kaufen": true, "kddi": true, "ke": true, "kerryhotels": true, "kerryproperties": true, "kfh": true, "kg": true, "kh": true, "ki": true, "kia": true, "kids": true, "kim": true, "kindle": true, "kitchen": true, "kiwi": true, "km": true, "kn": true, "koeln": true, "komatsu": true, "kosher": true, "kp": true, "kpmg": true, "kpn": true, "kr": true, "krd": true, "kred": true, "kuokgroup": true, "kw": true, "ky": true, "kyoto": true, "kz": true, "la": true, "lacaixa": true, "lamborghini": true, "lamer": true, "land": true, "landrover": true, "lanxess": true, "lasalle": true, "lat": true, "latino": true, "latrobe": true, "law": true, "lawyer": true, "lb": true, "lc": true, "lds": true, "lease": true, "leclerc": true, "lefrak": true, "legal": true, "lego": true, "lexus": true, "lgbt": true, "li": true, "lidl": true, "life": true, "lifeinsurance": true, "lifestyle": true, "lighting": true, "like": true, "lilly": true, "limited": true, "limo": true, "lincoln": true, "link": true, "live": true, "living": true, "lk": true, "llc": true, "llp": true, "loan": true, "loans": true, "locker": true, "locus": true, "lol": true, "london": true, "lotte": true, "lotto": true, "love": true, "lpl": true, "lplfinancial": true, "lr": true, "ls": true, "lt": true, "ltd": true, "ltda": true, "lu": true, "lundbeck": true, "luxe": true, "luxury": true, "lv": true, "ly": true, "ma": true, "madrid": true, "maif": true, "maison": true, "makeup": true, "man": true, "management": true, "mango": true, "map": true, "market": true, "marketing": true, "markets": true, "marriott": true, "marshalls": true, "mattel": true, "mba": true, "mc": true, "mckinsey": true, "md": true, "me": true, "med": true, "media": true, "meet": true, "melbourne": true, "meme": true, "memorial": true, "men": true, "menu": true, "merck": true, "merckmsd": true, "mg": true, "mh": true, "miami": true, "microsoft": true, "mil": true, "mini": true, "mint": true, "mit": true, "mitsubishi": true, "mk": true, "ml": true, "mlb": true, "mls": true, "mm": true, "mma": true, "mn": true, "mo": true, "mobi": true, "mobile": true, "moda": true, "moe": true, "moi": true, "mom": true, "monash": true, "money": true, "monster": true, "mormon": true, "mortgage": true, "moscow": true, "moto": true, "motorcycles": true, "mov": true, "movie": true, "mp": true, "mq": true, "mr": true, "ms": true, "msd": true, "mt": true, "mtn": true, "mtr": true, "mu": true, "museum": true, "music": true, "mv": true, "mw": true, "mx": true, "my": true, "mz": true, "na": true, "nab": true, "nagoya": true, "name": true, "navy": true, "nba": true, "nc": true, "ne": true, "nec": true, "net": true, "netbank": true, "netflix": true, "network": true, "neustar": true, "new": true, "news": true, "next": true, "nextdirect": true, "nexus": true, "nf": true, "nfl": true, "ng": true, "ngo": true, "nhk": true, "ni": true, "nico": true, "nike": true, "nikon": true, "ninja": true, "nissan": true, "nissay": true, "nl": true, "no": true, "nokia": true, "norton": true, "now": true, "nowruz": true, "nowtv": true, "np": true, "nr": true, "nra": true, "nrw": true, "ntt": true, "nu": true, "nyc": true, "nz": true, "obi": true, "observer": true, "office": true, "okinawa": true, "olayan": true, "olayangroup": true, "ollo": true, "om": true, "omega": true, "one": true, "ong": true, "onl": true, "online": true, "ooo": true, "open": true, "oracle": true, "orange": true, "org": true, "organic": true, "origins": true, "osaka": true, "otsuka": true, "ott": true, "ovh": true, "pa": true, "page": true, "panasonic": true, "paris": true, "pars": true, "partners": true, "parts": true, "party": true, "pay": true, "pccw": true, "pe": true, "pet": true, "pf": true, "pfizer": true, "pg": true, "ph": true, "pharmacy": true, "phd": true, "philips": true, "phone": true, "photo": true, "photography": true, "photos": true, "physio": true, "pics": true, "pictet": true, "pictures": true, "pid": true, "pin": true, "ping": true, "pink": true, "pioneer": true, "pizza": true, "pk": true, "pl": true, "place": true, "play": true, "playstation": true, "plumbing": true, "plus": true, "pm": true, "pn": true, "pnc": true, "pohl": true, "poker": true, "politie": true, "porn": true, "post": true, "pr": true, "praxi": true, "press": true, "prime": true, "pro": true, "prod": true, "productions": true, "prof": true, "progressive": true, "promo": true, "properties": true, "property": true, "protection": true, "pru": true, "prudential": true, "ps": true, "pt": true, "pub": true, "pw": true, "pwc": true, "py": true, "qa": true, "qpon": true, "quebec": true, "quest": true, "racing": true, "radio": true, "re": true, "read": true, "realestate": true, "realtor": true, "realty": true, "recipes": true, "red": true, "redumbrella": true, "rehab": true, "reise": true, "reisen": true, "reit": true, "reliance": true, "ren": true, "rent": true, "rentals": true, "repair": true, "report": true, "republican": true, "rest": true, "restaurant": true, "review": true, "reviews": true, "rexroth": true, "rich": true, "richardli": true, "ricoh": true, "ril": true, "rio": true, "rip": true, "ro": true, "rocks": true, "rodeo": true, "rogers": true, "room": true, "rss": true, "rsvp": true, "ru": true, "rugby": true, "ruhr": true, "run": true, "rw": true, "rwe": true, "ryukyu": true, "sa": true, "saarland": true, "safe": true, "safety": true, "sakura": true, "sale": true, "salon": true, "samsclub": true, "samsung": true, "sandvik": true, "sandvikcoromant": true, "sanofi": true, "sap": true, "sarl": true, "sas": true, "save": true, "saxo": true, "sb": true, "sbi": true, "sbs": true, "sc": true, "scb": true, "schaeffler": true, "schmidt": true, "scholarships": true, "school": true, "schule": true, "schwarz": true, "science": true, "scot": true, "sd": true, "se": true, "search": true, "seat": true, "secure": true, "security": true, "seek": true, "select": true, "sener": true, "services": true, "seven": true, "sew": true, "sex": true, "sexy": true, "sfr": true, "sg": true, "sh": true, "shangrila": true, "sharp": true, "shell": true, "shia": true, "shiksha": true, "shoes": true, "shop": true, "shopping": true, "shouji": true, "show": true, "si": true, "silk": true, "sina": true, "singles": true, "site": true, "sj": true, "sk": true, "ski": true, "skin": true, "sky": true, "skype": true, "sl": true, "sling": true, "sm": true, "smart": true, "smile": true, "sn": true, "sncf": true, "so": true, "soccer": true, "social": true, "softbank": true, "software": true, "sohu": true, "solar": true, "solutions": true, "song": true, "sony": true, "soy": true, "spa": true, "space": true, "sport": true, "spot": true, "sr": true, "srl": true, "ss": true, "st": true, "stada": true, "staples": true, "star": true, "statebank": true, "statefarm": true, "stc": true, "stcgroup": true, "stockholm": true, "storage": true, "store": true, "stream": true, "studio": true, "study": true, "style": true, "su": true, "sucks": true, "supplies": true, "supply": true, "support": true, "surf": true, "surgery": true, "suzuki": true, "sv": true, "swatch": true, "swiss": true, "sx": true, "sy": true, "sydney": true, "systems": true, "sz": true, "tab": true, "taipei": true, "talk": true, "taobao": true, "target": true, "tatamotors": true, "tatar": true, "tattoo": true, "tax": true, "taxi": true, "tc": true, "tci": true, "td": true, "tdk": true, "team": true, "tech": true, "technology": true, "tel": true, "temasek": true, "tennis": true, "teva": true, "tf": true, "tg": true, "th": true, "thd": true, "theater": true, "theatre": true, "tiaa": true, "tickets": true, "tienda": true, "tips": true, "tires": true, "tirol": true, "tj": true, "tjmaxx": true, "tjx": true, "tk": true, "tkmaxx": true, "tl": true, "tm": true, "tmall": true, "tn": true, "to": true, "today": true, "tokyo": true, "tools": true, "top": true, "toray": true, "toshiba": true, "total": true, "tours": true, "town": true, "toyota": true, "toys": true, "tr": true, "trade": true, "trading": true, "training": true, "travel": true, "travelers": true, "travelersinsurance": true, "trust": true, "trv": true, "tt": true, "tube": true, "tui": true, "tunes": true, "tushu": true, "tv": true, "tvs": true, "tw": true, "tz": true, "ua": true, "ubank": true, "ubs": true, "ug": true, "uk": true, "unicom": true, "university": true, "uno": true, "uol": true, "ups": true, "us": true, "uy": true, "uz": true, "va": true, "vacations": true, "vana": true, "vanguard": true, "vc": true, "ve": true, "vegas": true, "ventures": true, "verisign": true, "versicherung": true, "vet": true, "vg": true, "vi": true, "viajes": true, "video": true, "vig": true, "viking": true, "villas": true, "vin": true, "vip": true, "virgin": true, "visa": true, "vision": true, "viva": true, "vivo": true, "vlaanderen": true, "vn": true, "vodka": true, "volvo": true, "vote": true, "voting": true, "voto": true, "voyage": true, "vu": true, "wales": true, "walmart": true, "walter": true, "wang": true, "wanggou": true, "watch": true, "watches": true, "weather": true, "weatherchannel": true, "webcam": true, "weber": true, "website": true, "wed": true, "wedding": true, "weibo": true, "weir": true, "wf": true, "whoswho": true, "wien": true, "wiki": true, "williamhill": true, "win": true, "windows": true, "wine": true, "winners": true, "wme": true, "woodside": true, "work": true, "works": true, "world": true, "wow": true, "ws": true, "wtc": true, "wtf": true, "xbox": true, "xerox": true, "xihuan": true, "xin": true, "xn--11b4c3d": true, "xn--1ck2e1b": true, "xn--1qqw23a": true, "xn--2scrj9c": true, "xn--30rr7y": true, "xn--3bst00m": true, "xn--3ds443g": true, "xn--3e0b707e": true, "xn--3hcrj9c": true, "xn--3pxu8k": true, "xn--42c2d9a": true, "xn--45br5cyl": true, "xn--45brj9c": true, "xn--45q11c": true, "xn--4dbrk0ce": true, "xn--4gbrim": true, "xn--54b7fta0cc": true, "xn--55qw42g": true, "xn--55qx5d": true, "xn--5su34j936bgsg": true, "xn--5tzm5g": true, "xn--6frz82g": true, "xn--6qq986b3xl": true, "xn--80adxhks": true, "xn--80ao21a": true, "xn--80aqecdr1a": true, "xn--80asehdb": true, "xn--80aswg": true, "xn--8y0a063a": true, "xn--90a3ac": true, "xn--90ae": true, "xn--90ais": true, "xn--9dbq2a": true, "xn--9et52u": true, "xn--9krt00a": true, "xn--b4w605ferd": true, "xn--bck1b9a5dre4c": true, "xn--c1avg": true, "xn--c2br7g": true, "xn--cck2b3b": true, "xn--cckwcxetd": true, "xn--cg4bki": true, "xn--clchc0ea0b2g2a9gcd": true, "xn--czr694b": true, "xn--czrs0t": true, "xn--czru2d": true, "xn--d1acj3b": true, "xn--d1alf": true, "xn--e1a4c": true, "xn--eckvdtc9d": true, "xn--efvy88h": true, "xn--fct429k": true, "xn--fhbei": true, "xn--fiq228c5hs": true, "xn--fiq64b": true, "xn--fiqs8s": true, "xn--fiqz9s": true, "xn--fjq720a": true, "xn--flw351e": true, "xn--fpcrj9c3d": true, "xn--fzc2c9e2c": true, "xn--fzys8d69uvgm": true, "xn--g2xx48c": true, "xn--gckr3f0f": true, "xn--gecrj9c": true, "xn--gk3at1e": true, "xn--h2breg3eve": true, "xn--h2brj9c": true, "xn--h2brj9c8c": true, "xn--hxt814e": true, "xn--i1b6b1a6a2e": true, "xn--imr513n": true, "xn--io0a7i": true, "xn--j1aef": true, "xn--j1amh": true, "xn--j6w193g": true, "xn--jlq480n2rg": true, "xn--jvr189m": true, "xn--kcrx77d1x4a": true, "xn--kprw13d": true, "xn--kpry57d": true, "xn--kput3i": true, "xn--l1acc": true, "xn--lgbbat1ad8j": true, "xn--mgb9awbf": true, "xn--mgba3a3ejt": true, "xn--mgba3a4f16a": true, "xn--mgba7c0bbn0a": true, "xn--mgbaam7a8h": true, "xn--mgbab2bd": true, "xn--mgbah1a3hjkrd": true, "xn--mgbai9azgqp6j": true, "xn--mgbayh7gpa": true, "xn--mgbbh1a": true, "xn--mgbbh1a71e": true, "xn--mgbc0a9azcg": true, "xn--mgbca7dzdo": true, "xn--mgbcpq6gpa1a": true, "xn--mgberp4a5d4ar": true, "xn--mgbgu82a": true, "xn--mgbi4ecexp": true, "xn--mgbpl2fh": true, "xn--mgbt3dhd": true, "xn--mgbtx2b": true, "xn--mgbx4cd0ab": true, "xn--mix891f": true, "xn--mk1bu44c": true, "xn--mxtq1m": true, "xn--ngbc5azd": true, "xn--ngbe9e0a": true, "xn--ngbrx": true, "xn--node": true, "xn--nqv7f": true, "xn--nqv7fs00ema": true, "xn--nyqy26a": true, "xn--o3cw4h": true, "xn--ogbpf8fl": true, "xn--otu796d": true, "xn--p1acf": true, "xn--p1ai": true, "xn--pgbs0dh": true, "xn--pssy2u": true, "xn--q7ce6a": true, "xn--q9jyb4c": true, "xn--qcka1pmc": true, "xn--qxa6a": true, "xn--qxam": true, "xn--rhqv96g": true, "xn--rovu88b": true, "xn--rvc1e0am3e": true, "xn--s9brj9c": true, "xn--ses554g": true, "xn--t60b56a": true, "xn--tckwe": true, "xn--tiq49xqyj": true, "xn--unup4y": true, "xn--vermgensberater-ctb": true, "xn--vermgensberatung-pwb": true, "xn--vhquv": true, "xn--vuq861b": true, "xn--w4r85el8fhu5dnra": true, "xn--w4rs40l": true, "xn--wgbh1c": true, "xn--wgbl6a": true, "xn--xhq521b": true, "xn--xkc2al3hye2a": true, "xn--xkc2dl3a5ee0h": true, "xn--y9a3aq": true, "xn--yfro4i67o": true, "xn--ygbi2ammx": true, "xn--zfr164b": true, "xxx": true, "xyz": true, "yachts": true, "yahoo": true, "yamaxun": true, "yandex": true, "ye": true, "yodobashi": true, "yoga": true, "yokohama": true, "you": true, "youtube": true, "yt": true, "yun": true, "za": true, "zappos": true, "zara": true, "zero": true, "zip": true, "zm": true, "zone": true, "zuerich": true, "zw": true}

/*
©    版权符号
®    注册商标符号
℗    录音版权符号
℠    服务标记符号
™    商标符号
*/
var comesyms string = "©®℗℠™"                                                                                                     //Commerce Symbol
var cncvdcgmr *regexp.Regexp = regexp.MustCompile("(?ism)^[0-9a-zA-Z" + cnc + gkc + "]+[,\\-][0-9\\-,a-zA-Z" + cnc + gkc + "]+$") //cnc value dash comma greek
var cncomr *regexp.Regexp = regexp.MustCompile("(?ism)^[" + cnc + "]+[·][·" + cnc + "]+$")                                        //cnc with o=·
var mathsyms string = "=°±×÷‖‰′←↑→↓↔↕↖↗↘↙⇒⇔∀∂∈√∝∞∠∥∧∨∩∪∫∬∮∯∰∴∵∷∽≈≌≠≡≤≥≮≯⊂⊃⊆⊇⊕⊙⊥⌒〃＝￢￣"
var cncfr *regexp.Regexp = regexp.MustCompile("(?ism)[" + cnc + "]+")
var cnwordmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z0-9~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,./ ]*[" + cnc + "]+[a-zA-Z0-9~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,./ " + cnc + "]*$")
var cncmr *regexp.Regexp = regexp.MustCompile("(?ism)^[" + cnc + "]+$")
var ensenmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z 0-9" + enp4r + "]+$")
var encmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z]+$")
var enclmr *regexp.Regexp = regexp.MustCompile("(?sm)^[a-z]+$")
var encumr *regexp.Regexp = regexp.MustCompile("(?sm)^[A-Z][a-zA-Z]*$")
var cncvmr *regexp.Regexp = regexp.MustCompile("(?ism)^[" + cnc + "]*[0-9][0-9" + cnc + "]*$")
var cncvdmr *regexp.Regexp = regexp.MustCompile("(?ism)^[0-9" + cnc + "]*[\\-0-9][\\-0-9" + cnc + "]+$")
var cncvdsmr *regexp.Regexp = regexp.MustCompile("(?ism)^[0-9" + cnc + "]*[ \\-0-9][ \\-0-9" + cnc + "]+$")
var cncpmr *regexp.Regexp = regexp.MustCompile("(?ism)^[0-9" + cnc + "]*[（][（）" + cnc + "]+$")
var cncemr *regexp.Regexp = regexp.MustCompile("(?ism)^[0-9" + cnc + "]*[\\()][\\(\\)" + cnc + "]+$") //e=english paren
var cnptfr *regexp.Regexp = regexp.MustCompile("(?ism)[" + cnp + "]+")
var encfr *regexp.Regexp = regexp.MustCompile("(?ism)[a-zA-Z]+")                                            //findregex
var enptfr *regexp.Regexp = regexp.MustCompile("(?ism)[" + enptrs + "]+")                                   //findregex
var enptnsfr *regexp.Regexp = regexp.MustCompile("(?ism)[" + enptnsrs + "]+")                               //findregex
var enptnsdfr *regexp.Regexp = regexp.MustCompile("(?ism)[" + enptnsdrs + "]+")                             //findregex
var encvdsmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z0-9]+[ \\-][a-zA-Z0-9 \\-]+$")              //enc value space dash
var enclumr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-z0-9]+[A-Z][a-zA-Z0-9]*$")                       //enc lower start + upper
var cncvdslmr *regexp.Regexp = regexp.MustCompile("(?ism)[0-9\\- 　" + cnc + "]+[/∕][0-9\\- 　" + cnc + "]+") //cnc value dash leftslash
var encvnsmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z]*[0-9]+[a-zA-Z0-9]*$")                     //english number no space
var encvsmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z0-9]+[ ]+[a-zA-Z0-9 ]+$")                    //findregex
var encvsdmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z0-9\\-]*[ ]+[a-zA-Z0-9\\-]*$")              //english chars and space and value and dash full match regex
var encmsmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z]+[ \t]+[a-zA-Z]+$")                         //english must have space full match regex
var encmslmr *regexp.Regexp = regexp.MustCompile("(?sm)^[a-z]+[ \t]+[a-z \t]+$")                            //english must have space lower full match regex
var encmsumr *regexp.Regexp = regexp.MustCompile("(?sm)^[A-Z][a-zA-Z]*[ \t]+[a-zA-Z \t]+$")                 //english must have space upper full match regex
var encmdmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z]+[\\-][a-zA-Z\\-]+$")                       //english must have space full match regex
var encvdmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z0-9]+[\\-][a-zA-Z0-9\\-]+$")                 //english value dash
var encsmr *regexp.Regexp = regexp.MustCompile("(?ism)^[a-zA-Z \t]+$")                                      //english and space full match regex
var notextre *regexp.Regexp = regexp.MustCompile("(?ism)[^" + enchars + digits + enptrs + cnp + mathsyms + chsps + tunits + comesyms + enchars + cnc + "]+")
var umre *regexp.Regexp = regexp.MustCompile("^[0-9]+$")
var ipv4re *regexp.Regexp = regexp.MustCompile("^[0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}[.][0-9]{1,3}$")
var linendre *regexp.Regexp = regexp.MustCompile("(?ism)[\r\n]+")
var enptre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enptrs + "]+$")
var cnenptre *regexp.Regexp = regexp.MustCompile("(?ism)^[" + enptrs + cnp + "]+$")
var wordre *regexp.Regexp = regexp.MustCompile("(?ism)[" + enchars + digits + enchars + cnc + "]([ _.][^" + enchars + digits + enchars + cnc + "])*")
var logroot string
var logf *os.File
var httpscer = `-----BEGIN CERTIFICATE-----
MIIF3zCCBEegAwIBAgIQcfFUNB3nronOSXOjb9zBqjANBgkqhkiG9w0BAQwFADBZ
MQswCQYDVQQGEwJDTjElMCMGA1UEChMcVHJ1c3RBc2lhIFRlY2hub2xvZ2llcywg
SW5jLjEjMCEGA1UEAxMaVHJ1c3RBc2lhIFJTQSBEViBUTFMgQ0EgRzMwHhcNMjQw
NTEwMDAwMDAwWhcNMjQwODA4MjM1OTU5WjASMRAwDgYDVQQDEwdoNGdhLmNuMIIB
IjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAorhaaPKceG71DNKmrKpW0uW0
5ob+ciCRcGM1ScDm3l9TV0hSKnhz7cAnKVolVz9COE0l11LXvuAZVXy3D37cZfwc
4FS7XuRRsHxhbeIJgQP3DZQmDDve57KctZOF6fY4CTYFMIBDS6BIE9fST4t3Ubaf
4PclADP/w6qqH5Ibwiz1E05FONDKAyDxCq/ynFtv1cOXbot1OeiHCFmhqUuxJ7H7
qeAxaNz3CsBN3xqSHJhDeu4CjddajFgAl8Y0k7TL+n5Wc+1xfnRpe7NylkyDfXNG
UeOOwgiSNVY0t0aIIMJhPsIChdggPhU50aSVTuyR3w604S+0UrPbO+HSd3D8ZQID
AQABo4ICaDCCAmQwHwYDVR0jBBgwFoAUyPPFCRszol+mEquQ1gC2XPyNHAYwHQYD
VR0OBBYEFNfufRgckAYwkMxVtUs/loNhqDmjMA4GA1UdDwEB/wQEAwIFoDAMBgNV
HRMBAf8EAjAAMB0GA1UdJQQWMBQGCCsGAQUFBwMBBggrBgEFBQcDAjBJBgNVHSAE
QjBAMDQGCysGAQQBsjEBAgIxMCUwIwYIKwYBBQUHAgEWF2h0dHBzOi8vc2VjdGln
by5jb20vQ1BTMAgGBmeBDAECATB9BggrBgEFBQcBAQRxMG8wQgYIKwYBBQUHMAKG
Nmh0dHA6Ly9jcnQudHJ1c3QtcHJvdmlkZXIuY24vVHJ1c3RBc2lhUlNBRFZUTFND
QUczLmNydDApBggrBgEFBQcwAYYdaHR0cDovL29jc3AudHJ1c3QtcHJvdmlkZXIu
Y24wggEFBgorBgEEAdZ5AgQCBIH2BIHzAPEAdgB2/4g/Crb7lVHCYcz1h7o0tKTN
uyncaEIKn+ZnTFo6dAAAAY9gTKwOAAAEAwBHMEUCIQCrg8iUodZ/vN0G4Y4h0MzH
wrN/492W7eRSHD2PXTyJ9wIgPGFpv+TXmaoftOw0Sck9a9KFkQkhotnuAjZFCdWx
4FYAdwA/F0tP1yJHWJQdZRyEvg0S7ZA3fx+FauvBvyiF7PhkbgAAAY9gTKvyAAAE
AwBIMEYCIQDfHOP87JsynEJb1gdeJHtkJ8aui9w7GMCTBJVdxo9tZQIhAO1Pk4gy
cgNyt/eu3+zKzD0PxwjkUTAgubnf0TK3gsjqMBIGA1UdEQQLMAmCB2g0Z2EuY24w
DQYJKoZIhvcNAQEMBQADggGBAC6RHaYUU/Q48ehZZLB7fxJzAwhTdbQzKv6420uO
Ew28Pxno2jk0UQBt/QNxGOJ+13rF/TdcvHy3L+OqccTWyeZFNN1ZHRUbC7TmxpRc
CovltVO2tutNr53Ktaff78z8QUIWBKYNPqgVKd8V0rtx11ctVo8vlizK7nxgiEkp
bp4eEmc3QQOkEyAl6gSivVfpSeLwF3eOocBPaApQ/5BKabcv80ljrN7yCRTsAi56
scav4N8dn98yOEOLrXAeL3riZuLLGAFskPZzcsHV0R6hk7Y5HPeLHMW/YDvxSi5N
/7vyASth2u2Ype1SfGu5LsQ9ds7SAXfM/dS0Ey/PqZb+EKu6QncgvciCTImcGjxm
s9F5LzVDP/6vlo0JIp2iKJ/kx1b/SZG+TR49qqJwcaLJO0LyWUC3nQQDF0ArTlIH
cOsiXVFVwWnBlQxQ+FfVgD6EYYH/0Za4dZ+rVcTXQjIqKH1Jek81XUaPTBeJWGAy
i7oR8v2wyBusxjWA20P09z08Wg==
-----END CERTIFICATE-----
`

var httpskey = `-----BEGIN RSA PRIVATE KEY-----
MIIEogIBAAKCAQEAorhaaPKceG71DNKmrKpW0uW05ob+ciCRcGM1ScDm3l9TV0hS
Knhz7cAnKVolVz9COE0l11LXvuAZVXy3D37cZfwc4FS7XuRRsHxhbeIJgQP3DZQm
DDve57KctZOF6fY4CTYFMIBDS6BIE9fST4t3Ubaf4PclADP/w6qqH5Ibwiz1E05F
ONDKAyDxCq/ynFtv1cOXbot1OeiHCFmhqUuxJ7H7qeAxaNz3CsBN3xqSHJhDeu4C
jddajFgAl8Y0k7TL+n5Wc+1xfnRpe7NylkyDfXNGUeOOwgiSNVY0t0aIIMJhPsIC
hdggPhU50aSVTuyR3w604S+0UrPbO+HSd3D8ZQIDAQABAoIBACg6P0+2uuwjMj3L
Th1dtz1IQKLFON5qIsqQHDpxkCHlmyr23ClXwgFDAet9N8IMB4j3uaUz+9ZafKjf
vjn8eOxVmaX0DKZ296MT/No3iXX1zvvyZj2cB41sYMWbBP5EOrI8Qqgs7XYi1+7f
6kR0DDmNVpU9RE56jH6JEKnhay9jnPzsuVVs2FBb4tUGdLyc2/xF2uGChd887vKU
wEzj3vDWxg2h7AK967Sbq0g7O/N8Z1Jm46fs6WRNe36l34w5jHhJ0OE+LyfJ6cGn
84LbQHLEIpBIuQtrOh+18p6vPoS59oKobgOTo6mX25T5H3eo1A4hLZ8ByjtjVzM2
9Md86gECgYEAz4kT17EuqIh/kfcY8OsgHlMw0fj4xjmfZ6kY7nR1fpLwz91j5Rkc
RU3qOaLTkWVRmIBSVA9oRF/yIWWkEy7t11w4jI3nSfN07Vym8FAmmu5RfLJVdoxb
jlY+/aw3CIxCPk6dldM9Z+gipT6pb0SFY+1oqvyFrrj8NKioDk1GIkECgYEAyLge
E+AU8QP/NSi+AYyMnlB0496Xt8o8Md3JvWM5bXFNf0hEZshf/PCTt/ZF3L4YpN4B
f85oPW8wT7GG70Xaoctk9d7Vc3L23W18vME42TNijHf4YSSDHo871dwqsBaQE1E8
x0Qh8/KJzeq52pi6vLPJLtT3vahrKrjL+/8pySUCgYALdDRNJjE+CfKIesu8mC14
nvzFyejo/8slbHa8yl6lsrRptH1L6pvd01QHBE6K6r2bHhHtI8CMbYMuhq6MhH2J
8kQItdg7A53Db+aiwrmuuVJ0AF+pIEv5ShdF5thOt3b8e1hFKZhtAKnQ1umBA5Yd
EsBBF5jFMN5yhZBo4ajqQQKBgCUAE8NULmgTdYsmHIiKkS1p5XJQCSW/KQOEP/ki
fmaXWVLaTomn7FHjQ0fJJS3A+SgDKMGXmg2hHoXCUv5uoRPsO4s7bZufmLROx4zA
Dau0VjlQsD+wDF+oxb3xnQjiz+JPumV9QMkIb7C+0U3jk6DPf4mbhqO2lTLF6Axn
CBvlAoGAdiuy26VlwhPHI1GfZbcSL6MjJkhjUECQCF/PDzKPIUVuAJIG59+zgcrE
HPkQJ2Z9rJAs6JLnLlqPu4/6RFV0tYYodbEafUUlP4AtkUxCX/uvL4PT1KdcG2dN
x8GzkCW69lk16Qi2Lw8TRo37d98QMJ7qRwo3YrFqTUCjGDMVQQQ=
-----END RSA PRIVATE KEY-----
`

//go:embed walogwords.txt.flate
var wordsz []byte

var svgs = []string{
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M222-255q63-40 124.5-60.5T480-336q72 0 134 20.5T739-255q44-54 62.5-109T820-480q0-145-97.5-242.5T480-820q-145 0-242.5 97.5T140-480q0 61 19 116t63 109Zm257.814-195Q422-450 382.5-489.686q-39.5-39.686-39.5-97.5t39.686-97.314q39.686-39.5 97.5-39.5t97.314 39.686q39.5 39.686 39.5 97.5T577.314-489.5q-39.686 39.5-97.5 39.5Zm-.219 370q-83.146 0-156.275-31.5t-127.225-86Q142-252 111-324.841 80-397.681 80-480.5q0-82.819 31.5-155.659Q143-709 197.5-763t127.341-85.5Q397.681-880 480.5-880q82.819 0 155.659 31.5Q709-817 763-763t85.5 127Q880-563 880-480.266q0 82.734-31.5 155.5T763-197.5q-54 54.5-127.129 86T479.595-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M200-521v-40q0-72 33-131t87-97l-75-75 36-36 84.5 84q25.847-12 55.174-18.5Q450-841 480-841t59.5 6.5Q569-828 595-816l84-84 36 36-75 75q54 38 87 97.242 33 59.243 33 130.931V-521H200Zm400-80q17 0 28.5-11.5T640-641q0-17-11.5-28.5T600-681q-17 0-28.5 11.5T560-641q0 17 11.5 28.5T600-601Zm-240 0q17 0 28.5-11.5T400-641q0-17-11.5-28.5T360-681q-17 0-28.5 11.5T320-641q0 17 11.5 28.5T360-601ZM480-40q-117 0-198.5-81.5T200-320v-161h560v161q0 117-81.5 198.5T480-40Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-410h60v-120h120v-60H510v-120h-60v120H330v60h120v120Zm30 330Q319-217 239.5-334.5T160-552q0-150 96.5-239T480-880q127 0 223.5 89T800-552q0 100-79.5 217.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-410h60v-120h120v-60H510v-120h-60v120H330v60h120v120Zm30 251q133-121 196.5-219.5T740-552q0-117.79-75.292-192.895Q589.417-820 480-820t-184.708 75.105Q220-669.79 220-552q0 75 65 173.5T480-159Zm0 79Q319-217 239.5-334.5T160-552q0-150 96.5-239T480-880q127 0 223.5 89T800-552q0 100-79.5 217.5T480-80Zm0-480Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-120q-100 0-170-70t-70-170q0-93 60.5-160T450-598v-242h60v242q90 11 150 78t60 160q0 100-70 170t-170 70Zm0-60q68 0 117-43t60-107H303q11 64 60.5 107T480-180ZM302-390h356q-11-65-60.5-107.5T480-540q-67 0-117 42.5T302-390Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M720-610q-45 0-77.5-32.5T610-720q0-46 32.5-78t77.5-32q46 0 78 32t32 78q0 45-32 77.5T720-610ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q36 0 71 6t67 18q-32 24-50 60t-18 76q0 70 50 120t120 50q40 0 76-18t60-50q12 32 18 67t6 71q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-480Zm-400 0q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q36 0 71 6t67 18q-14 10-25 22.5T574-807q-23-7-46-10t-48-3q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140q142 0 241-99.5T820-480q0-25-3-48t-10-46q14-8 26.5-19t22.5-25q12 32 18 67t6 71q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480Zm640-130q-45 0-77.5-32.5T610-720q0-46 32.5-78t77.5-32q46 0 78 32t32 78q0 45-32 77.5T720-610Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m274-450 248 248-42 42-320-320 320-320 42 42-248 248h526v60H274Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-332 146-146-42-42-74 74v-182h-60v182l-74-74-42 42 146 146Zm0 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-332 146-146-42-42-74 74v-182h-60v182l-74-74-42 42 146 146Zm0 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 42-42-74-74h182v-60H448l74-74-42-42-146 146 146 146Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 42-42-74-74h182v-60H448l74-74-42-42-146 146 146 146Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 146-146-146-146-42 42 74 74H330v60h182l-74 74 42 42Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-334 146-146-146-146-42 42 74 74H330v60h182l-74 74 42 42Zm0 254q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-332h60v-182l74 74 42-42-146-146-146 146 42 42 74-74v182Zm30 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-332h60v-182l74 74 42-42-146-146-146 146 42 42 74-74v182Zm30 252q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M686-450H160v-60h526L438-758l42-42 320 320-320 320-42-42 248-248Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M686-450H160v-60h526L438-758l42-42 320 320-320 320-42-42 248-248Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M718-246 306-658v378h-60v-480h480v60H348l412 412-42 42Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M718-246 306-658v378h-60v-480h480v60H348l412 412-42 42Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M400-240 160-480l241-241 43 42-169 169h526v60H275l168 168-43 42Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M266-293 80-479l186-186 42 43-113 112h569L651-622l43-43 185 186-186 186-43-43 114-113H194l114 113-42 43Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M266-293 80-479l186-186 42 43-113 112h569L651-622l43-43 185 186-186 186-43-43 114-113H194l114 113-42 43Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M450-160H251q-88 0-149.5-61.5T40-371q0-78 50-137t127-71q20-97 94-158.5T482-799q112 0 189 81.5T748-522v24q72-2 122 46.5T920-329q0 69-50 119t-119 50H510v-318l83 83 43-43-156-156-156 156 43 43 83-83v318Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M250-160q-86 0-148-62T40-370q0-78 49.5-137.5T217-579q20-97 94-158.5T482-799q113 0 189.5 81.5T748-522v24q72-2 122 46.5T920-329q0 69-50 119t-119 50H510q-24 0-42-18t-18-42v-258l-83 83-43-43 156-156 156 156-43 43-83-83v258h241q45 0 77-32t32-77q0-45-32-77t-77-32h-63v-84q0-89-60.5-153T478-739q-89 0-150 64t-61 153h-19q-62 0-105 43.5T100-371q0 62 43.929 106.5Q187.857-220 250-220h140v60H250Zm230-290Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M280-80q-33 0-56.5-23.5T200-160v-400q0-33 23.5-56.5T280-640h400q33 0 56.5 23.5T760-560v400q0 33-23.5 56.5T680-80H280Zm170-78h60v-40h-60v40Zm0-70h60q0-29 15.5-53t34.5-46.5 34.5-46.5q15.5-24 15.5-54 0-54-37.5-92T480-558q-54 0-92 38t-38 92q0 30 15.5 54t34.5 46.5 34.5 46.5q15.5 24 15.5 53ZM240-710q0-23 13.5-36.5T290-760h380q23 0 36.5 13.5T720-710H240Zm40-120q0-23 13.5-36.5T330-880h300q23 0 36.5 13.5T680-830H280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M280-80q-33 0-56.5-23.5T200-160v-400q0-33 23.5-56.5T280-640h400q33 0 56.5 23.5T760-560v400q0 33-23.5 56.5T680-80H280Zm170-78h60v-40h-60v40Zm0-70h60q0-29 15.5-53t34.5-46.5 34.5-46.5q15.5-24 15.5-54 0-54-37.5-92T480-558q-54 0-92 38t-38 92q0 30 15.5 54t34.5 46.5 34.5 46.5q15.5 24 15.5 53ZM240-710q0-23 13.5-36.5T290-760h380q23 0 36.5 13.5T720-710H240Zm40-120q0-23 13.5-36.5T330-880h300q23 0 36.5 13.5T680-830H280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M310-80q-12.75 0-21.375-8.625T280-110v-676q0-12.75 8.625-21.375T310-816h90v-64h160v64h90q12.75 0 21.375 8.625T680-786v676q0 12.75-8.625 21.375T650-80H310Zm30-60h280v-616H340v616Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M310-80q-12.75 0-21.375-8.625T280-110v-676q0-12.75 8.625-21.375T310-816h90v-64h160v64h90q12.75 0 21.375 8.625T680-786v676q0 12.75-8.625 21.375T650-80H310Zm150-168 100-240h-60v-160L400-408h60v160Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m460-248 100-240h-60v-160L400-408h60v160ZM310-80q-12.75 0-21.375-8.625T280-110v-676q0-12.75 8.625-21.375T310-816h90v-64h160v64h90q12.75 0 21.375 8.625T680-786v676q0 12.75-8.625 21.375T650-80H310Zm30-60h280v-616H340v616Zm0 0h280-280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M150-120q-45.833 0-77.917-32.083Q40-184.167 40-230v-500q0-45.833 32.083-77.917Q104.167-840 150-840h330q45.833 0 77.917 32.083Q590-775.833 590-730v282h60q28.875 0 49.438 20.562Q720-406.875 720-378v128q0 13 8.5 21.5T750-220q13 0 21.5-8.5T780-250v-290q-32 0-56-19.5T700-610v-110h40v-80h40v80h60v-80h40v80h40v110q0 31-24 50.5T840-540v286q0 37.8-26.141 63.9t-64 26.1Q712-164 686-190.1T660-254v-138h-70v182q0-63-43.5-106.5T440-360H250q-37.8 0-63.9 26.141t-26.1 64Q160-232 186.1-206t63.9 26h190q12.75 0 21.375-8.675 8.625-8.676 8.625-21.5 0-12.825-8.625-21.325T440-240H250q-13 0-21.5-8.5T220-270q0-13 8.5-21.5T250-300h190q38 0 64 26t26 64q0 38-26 64t-64 26H150Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M150-120q-45.833 0-77.917-32.083Q40-184.167 40-230v-500q0-45.833 32.083-77.917Q104.167-840 150-840h330q45.833 0 77.917 32.083Q590-775.833 590-730v282h60q28.875 0 49.438 20.562Q720-406.875 720-378v128q0 13 8.5 21.5T750-220q13 0 21.5-8.5T780-250v-290q-32 0-56-19.5T700-610v-110h40v-80h40v80h60v-80h40v80h40v110q0 31-24 50.5T840-540v286q0 37.8-26.141 63.9t-64 26.1Q712-164 686-190.1T660-254v-138h-70v122q0 63-43.5 106.5T440-120H150Zm0-60h290q38 0 64-26t26-64q0-38-26-64t-64-26H250q-13 0-21.5 8.5T220-330q0 13 8.5 21.5T250-300h190q12.75 0 21.375 8.675 8.625 8.676 8.625 21.5 0 12.825-8.625 21.325T440-240H250q-37.8 0-63.9-26.141t-26.1-64Q160-368 186.1-394t63.9-26h190q23.71 0 46.855 8Q510-404 530-390v-340q0-21.25-14.375-35.625T480-780H150q-21.25 0-35.625 14.375T100-730v500q0 21.25 14.375 35.625T150-180Zm0 0h290-340 50Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M397-524q16.575 0 27.788-11.213Q436-546.425 436-563t-11.212-27.787Q413.575-602 397-602q-16.575 0-27.788 11.213Q358-579.575 358-563t11.212 27.787Q380.425-524 397-524Zm0 167q16.575 0 27.788-11.212Q436-379.425 436-396q0-16.575-11.212-27.788Q413.575-435 397-435q-16.575 0-27.788 11.212Q358-412.575 358-396q0 16.575 11.212 27.788Q380.425-357 397-357ZM268-539q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm128.571 296q9.429 0 16.929-7.2 7.5-7.2 7.5-16.8 0-9.6-7.286-16.8-7.285-7.2-17-7.2Q387-291 380-283.8q-7 7.2-7 16.8 0 9.6 7.071 16.8 7.072 7.2 16.5 7.2ZM268-372q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129-296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm167 144q16.575 0 27.787-11.213Q603-546.425 603-563t-11.213-27.787Q580.575-602 564-602t-27.787 11.213Q525-579.575 525-563t11.213 27.787Q547.425-524 564-524Zm0-144q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129 296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-167q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm84-163q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-114q16.575 0 27.787-11.212Q603-379.425 603-396q0-16.575-11.213-27.788Q580.575-435 564-435t-27.787 11.212Q525-412.575 525-396q0 16.575 11.213 27.788Q547.425-357 564-357Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M397-524q16.575 0 27.788-11.213Q436-546.425 436-563t-11.212-27.787Q413.575-602 397-602q-16.575 0-27.788 11.213Q358-579.575 358-563t11.212 27.787Q380.425-524 397-524Zm0 167q16.575 0 27.788-11.212Q436-379.425 436-396q0-16.575-11.212-27.788Q413.575-435 397-435q-16.575 0-27.788 11.212Q358-412.575 358-396q0 16.575 11.212 27.788Q380.425-357 397-357ZM268-539q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm128.571 296q9.429 0 16.929-7.2 7.5-7.2 7.5-16.8 0-9.6-7.286-16.8-7.285-7.2-17-7.2Q387-291 380-283.8q-7 7.2-7 16.8 0 9.6 7.071 16.8 7.072 7.2 16.5 7.2ZM268-372q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129-296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm167 144q16.575 0 27.787-11.213Q603-546.425 603-563t-11.213-27.787Q580.575-602 564-602t-27.787 11.213Q525-579.575 525-563t11.213 27.787Q547.425-524 564-524Zm0-144q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm129 296q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-167q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm.5-60q140.5 0 240-99.5T820-480q0-141-99.5-240.5t-240-99.5Q340-820 240-720.5T140-480q0 141 100 240.5T480.5-140ZM564-243q9.6 0 16.8-7.2 7.2-7.2 7.2-16.8 0-9.6-7.2-16.8-7.2-7.2-16.8-7.2-9.6 0-16.8 7.2-7.2 7.2-7.2 16.8 0 9.6 7.2 16.8 7.2 7.2 16.8 7.2Zm0-114q16.575 0 27.787-11.212Q603-379.425 603-396q0-16.575-11.213-27.788Q580.575-435 564-435t-27.787 11.212Q525-412.575 525-396q0 16.575 11.213 27.788Q547.425-357 564-357Zm-84-123Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M80 0v-121h800V0H80Zm82-227v-133l373-373 133 133-373 373H162Zm550-417L579-777l84-84q11-13 25-13.5t28 13.5l78 78q13 13 13 27.5T796-728l-84 84Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M80 0v-121h800V0H80Zm82-227v-133l373-373 133 133-373 373H162Zm60-60h45l315-315-45-45-315 315v45Zm490-357L579-777l84-84q11-13 25-13.5t28 13.5l78 78q13 13 13 27.5T796-728l-84 84ZM222-287Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M382-880q81 0 152 30.5t124.5 84Q712-712 742.5-639T773-481q0 85-31 158.5T658-195q-53 54-124.5 84.5T381-80q-54 0-106-13t-87-33q88-66 136.5-158T373-479q0-104-49-197T187-833q35-20 87.5-33.5T382-880Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M374-820q-20 0-41 2t-32 5q64 72 98 157t34 176q0 91-34 176.5T302-148q11 3 31 5.5t43 2.5q140.066 0 238.533-98Q713-336 713-480t-99.5-242Q514-820 374-820Zm8-60q80.825 0 151.913 30.5Q605-819 658.5-765.5t84 126.5Q773-566 773-481t-30.947 158.287q-30.948 73.288-84 127.5Q605-141 533.594-110.5 462.188-80 381-80q-54.377 0-106.188-13Q223-106 188-126q88-66 136.5-158T373-479.5Q373-583 324-676T187-833q35-20 87.468-33.5Q326.935-880 382-880Zm51 401Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M481-29 346-160H160v-186L26-480l134-134v-186h186l135-134 133 134h186v186l134 134-134 134v186H614L481-29Zm0-191q107.917 0 183.458-76.125Q740-372.25 740-481q0-107.917-75.542-183.458Q588.917-740 481-740q-108.75 0-184.875 75.542Q220-588.917 220-481q0 108.75 76.125 184.875T481-220Zm-.5-60q-83.5 0-142-58.5t-58.5-142q0-83.5 58.5-141.5t142-58q83.5 0 141.5 58t58 141.5q0 83.5-58 142T480.5-280Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M481-29 346-160H160v-186L26-480l134-134v-186h186l135-134 133 134h186v186l134 134-134 134v186H614L481-29Zm0-191q107.917 0 183.458-76.125Q740-372.25 740-481q0-107.917-75.542-183.458Q588.917-740 481-740q-108.75 0-184.875 75.542Q220-588.917 220-481q0 108.75 76.125 184.875T481-220Zm-.5-60q-83.5 0-142-58.5t-58.5-142q0-83.5 58.5-141.5t142-58q83.5 0 141.5 58t58 141.5q0 83.5-58 142T480.5-280Zm.5 167 107.917-107H740v-151l109-109-109-109v-151H589L481-849 371-740H220v151L111-480l109 109v151h150l111 107Zm-1-368Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-120q-66 0-125-23t-107-63l-78 78-42-42 78-78q-40-48-63-107t-23-125q0-150 105.5-255T480-840h360v360q0 149-105 254.5T480-120Zm-53-165 207-185q10-9 6-21.5T622-506l-162-16 97-133q4-5 3.5-10.5T556-676q-5-5-11.5-5t-11.5 5L327-491q-10 9-6 21.5t18 14.5l162 16-98 133q-3 5-3 10.5t5 10.5q5 5 11 5t11-5Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-120q-66 0-125-23t-107-63l-78 78-42-42 78-78q-40-48-63-107t-23-125q0-150 105.5-255T480-840h360v360q0 149-105 254.5T480-120Zm0-60q125 0 212.5-87.5T780-480v-300H480q-125 0-212.5 87.5T180-480q0 125 87.5 212.5T480-180Zm-53-105 207-185q10-9 6-21.5T622-506l-162-16 97-133q4-5 3.5-10.5T556-676q-5-5-11.5-5t-11.5 5L327-491q-10 9-6 21.5t18 14.5l162 16-98 133q-3 5-3 10.5t5 10.5q5 5 11 5t11-5Zm53-195Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-351 173-173-43-42-130 130-130-130-43 42 173 173Zm0 271q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-351 173-173-43-42-130 130-130-130-43 42 173 173Zm0 271q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M524-480 394-350l42 43 173-173-173-173-42 43 130 130ZM480-80q-83 0-156-31.5t-127-86Q143-252 111.5-325T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 155.5 31.5t127 85.5q54.5 54 86 127T880-480q0 82-31.5 155t-86 127.5q-54.5 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M524-480 394-350l42 43 173-173-173-173-42 43 130 130ZM480-80q-83 0-156-31.5t-127-86Q143-252 111.5-325T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 155.5 31.5t127 85.5q54.5 54 86 127T880-480q0 82-31.5 155t-86 127.5q-54.5 54.5-127 86T480-80Zm0-60q141 0 240.5-99.5T820-480q0-142-99.5-241T480-820q-142 0-241 99t-99 241q0 141 99 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m480-524 130 130 43-42-173-173-173 173 43 42 130-130Zm0 444q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-155.5t85.5-127q54-54.5 127-86T480-880q83 0 155.5 31.5t127 86q54.5 54.5 86 127T880-480q0 83-31.5 156t-86 127q-54.5 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m350-394 130-130 130 130 43-42-173-173-173 173 43 42ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-155.5t85.5-127q54-54.5 127-86T480-880q83 0 155.5 31.5t127 86q54.5 54.5 86 127T880-480q0 83-31.5 156t-86 127q-54.5 54-127 85.5T480-80Zm0-60q141 0 240.5-99T820-480q0-141-99.5-240.5T480-820q-142 0-241 99.5T140-480q0 142 99 241t241 99Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m263-263 290-143 143-290-290 143-143 290Zm217-177q-17 0-28.5-11.5T440-480q0-17 11.5-28.5T480-520q17 0 28.5 11.5T520-480q0 17-11.5 28.5T480-440Zm0 360q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M180-120q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18H180Zm0-60h600v-600L180-180Zm414-48v-88h-88v-50h88v-88h50v88h88v50h-88v88h-50ZM228-638h202v-50H228v50Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M354-120H180q-24 0-42-18.5T120-183v-176q44-5 75.5-34.5T227-466q0-43-31.5-72.5T120-573v-176q0-23 18-41.5t42-18.5h176q11-40 38-65.5t67-25.5q39 0 70 25.5t42 65.5h176q23 0 41.5 18.5T809-749v176q40 11 65.5 42t25.5 70q0 40-25.5 67T809-356v176q0 24-18.5 42T749-120H575q-5-48-38-77.5T461-227q-38 0-70 29.5T354-120Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M356-120H180q-24 0-42-18t-18-42v-176q44-5 75.5-34.5T227-463q0-43-31.5-72.5T120-570v-176q0-24 18-42t42-18h177q11-40 39.5-67t68.5-27q40 0 68.5 27t39.5 67h173q24 0 42 18t18 42v173q40 11 65.5 41.5T897-461q0 40-25.5 67T806-356v176q0 24-18 42t-42 18H570q-5-48-35.5-77.5T463-227q-41 0-71.5 29.5T356-120Zm-176-60h130q25-61 69.888-84 44.888-23 83-23T546-264q45 23 70 84h130v-235h45q20 0 33-13t13-33q0-20-13-33t-33-13h-45v-239H511v-48q0-20-13-33t-33-13q-20 0-33 13t-13 33v48H180v130q48.15 17.817 77.575 59.686Q287-514.445 287-462.777 287-412 257.5-370T180-310v130Zm329-330Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m813-61-59-59H570q-5-48-35.5-77.5T463-227q-41 0-71.5 29.5T356-120H180q-24 0-42-18t-18-42v-176q48-5 77.5-35.5T227-463q0-41-29.5-71.5T120-570v-184l-59-59 43-43 752 752-43 43Zm-7-179L240-806h117q11-40 39.5-67t68.5-27q40 0 68.5 27t39.5 67h173q24 0 42 18t18 42v173q40 11 65.5 41.5T897-461q0 40-25.5 67T806-356v116Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5ZM480-140q142.375 0 241.188-98.948Q820-337.895 820-480.465 820-506 816-531q-4-25-10-46-20 5-43.262 7-23.261 2-48.738 2-97.115 0-183.557-40Q444-648 383-722q-34 81-97.5 141.5T140-487v7q0 142.375 98.812 241.188Q337.625-140 480-140Zm0 60q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5ZM480-140q142.375 0 241.188-98.948Q820-337.895 820-480.465 820-506 816-531q-4-25-10-46-20 5-43.262 7-23.261 2-48.738 2-97.115 0-183.557-40Q444-648 383-722q-34 81-97.5 141.5T140-487v7q0 142.375 98.812 241.188Q337.625-140 480-140Zm0 60q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm-92-727q88 103 162.5 141T714-628q24 0 38-1t31-6q-45-81-122.5-133T480-820q-27 0-51 4t-41 9ZM149-558q48-18 109.5-81.5T346-793q-87 39-131.5 99.5T149-558Zm239-249Zm-42 14Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-40q23 0 46-3t46-8q86 67 192.5 46.5T927-119q44-74 30-158t-78-142v-3q64-57 77.5-141T927-721q-37-63-101.5-94.5T689-838q-32-57-87.5-89.5T480-960q-66 0-121.5 32.5T271-838q-72-9-136.5 22.5T33-721q-43 74-29.5 158T81-422v3Q17-361 3-277t30 158Q89-25 195.5-4.5T388.414-51Q411-46 434-43t46 3Zm0-60q-142.375 0-241.188-98.812Q140-297.625 140-440q0-124 77-216.5T411-773q-1 6-1 11.5v11.5q0 97.837 68.582 166.418Q547.163-515 645-515q45 0 83-14.5t67-39.5q12 30 18.5 62.5T820-440q0 142.375-98.812 241.188Q622.375-100 480-100ZM353.775-343Q331-343 315.5-358.725q-15.5-15.726-15.5-38.5Q300-420 315.725-435.5q15.726-15.5 38.5-15.5Q377-451 392.5-435.275q15.5 15.726 15.5 38.5Q408-374 392.275-358.5q-15.726 15.5-38.5 15.5Zm253 0Q584-343 568.5-358.725q-15.5-15.726-15.5-38.5Q553-420 568.725-435.5q15.726-15.5 38.5-15.5Q630-451 645.5-435.275q15.5 15.726 15.5 38.5Q661-374 645.275-358.5q-15.726 15.5-38.5 15.5Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M479.736-220Q622-220 721-319.344T820-560q0-39.102-8.5-75.051Q803-671 788-704q-28 21-60.609 32.5Q694.783-660 660-660q-55 0-101.5-28T480-761q-32 45-78.5 73T300-660q-34.783 0-67.391-11.5Q200-683 172-704q-15 33-23.5 69.5T140-560q0 141.312 99.267 240.656Q338.533-220 479.736-220ZM354.225-463Q377-463 392.5-478.725q15.5-15.726 15.5-38.5Q408-540 392.275-555.5q-15.726-15.5-38.5-15.5Q331-571 315.5-555.275q-15.5 15.726-15.5 38.5Q300-494 315.725-478.5q15.726 15.5 38.5 15.5Zm253 0Q630-463 645.5-478.725q15.5-15.726 15.5-38.5Q661-540 645.275-555.5q-15.726-15.5-38.5-15.5Q584-571 568.5-555.275q-15.5 15.726-15.5 38.5Q553-494 568.725-478.5q15.726 15.5 38.5 15.5ZM66-80q-26.145 0-44.072-19.5Q4-119 6-145l38-417q8-84 45.5-157t96-126.5q58.5-53.5 134-84T480-960q85 0 160.5 30.5t134 84Q833-792 870.5-719T916-562l38 417q2 26-15.928 45.5Q920.145-80 894-80H66Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-720q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-160 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm280 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-320 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm160 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-120 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-240 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm160 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm-480 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40-40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80-80q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40-40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 0q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm80 80q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6Zm40 40q-8 0-14-6t-6-14q0-8 6-14t14-6q8 0 14 6t6 14q0 8-6 14t-14 6ZM353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm-.264-60Q622-140 721-239.267q99-99.266 99-240.469Q820-622 721.188-721 622.375-820 480-820q-141.312 0-240.656 98.812Q140-622.375 140-480q0 141.312 99.267 240.656Q338.533-140 479.736-140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm-.264-60Q622-140 721-239.5T820-480v-12q-73 0-116-39.5T635-622q-7-14-18.717-21-11.716-7-25.283-7H370q-14.71 0-26.355 7T325-622q-26 52-69 91.5T140-491v11q0 141 99.267 240.5Q338.533-140 479.736-140ZM353.775-383Q331-383 315.5-398.725q-15.5-15.726-15.5-38.5Q300-460 315.725-475.5q15.726-15.5 38.5-15.5Q377-491 392.5-475.275q15.5 15.726 15.5 38.5Q408-414 392.275-398.5q-15.726 15.5-38.5 15.5Zm253 0Q584-383 568.5-398.725q-15.5-15.726-15.5-38.5Q553-460 568.725-475.5q15.726-15.5 38.5-15.5Q630-491 645.5-475.275q15.5 15.726 15.5 38.5Q661-414 645.275-398.5q-15.726 15.5-38.5 15.5Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M390-40q-51 0-90.5-30.5T246-149q-6-23-25.5-37T178-200q-16 0-30 6.5T124-175l-61-51q21-26 51-40t64-14q51 0 91 30.5t54 78.5q6 23 25 37t42 14q20 0 36-9.5t25-26.5L175-538q-17-24-14.5-53.5T184-642l263-256q11-11 25-16.5t28-5.5q14 0 28 5.5t25 16.5l263 256q21 20 23.5 50T825-538L520-116q-20 35-54 55.5T390-40Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m500-225 260-360-260-253-260 253 260 360ZM390-40q-51 0-90.5-30.5T246-149q-6-23-25.5-37T178-200q-16 0-30 6.5T124-175l-61-51q21-26 51-40t64-14q51 0 91 30.5t54 78.5q6 23 25 37t42 14q20 0 36-9.5t25-26.5L175-538q-17-24-14.5-53.5T184-642l263-256q11-11 25-16.5t28-5.5q14 0 28 5.5t25 16.5l263 256q21 20 23.5 50T825-538L520-116q-20 35-54 55.5T390-40Zm110-492Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M485-338h110q24 0 42-18t18-42v-112q0-24-18-42t-42-18H485v-113h127v-60H485q-24 0-42 18t-18 42v285q0 24 18 42t42 18Zm0-172h110v112H485v-112ZM260-200q-24 0-42-18t-18-42v-560q0-24 18-42t42-18h560q24 0 42 18t18 42v560q0 24-18 42t-42 18H260ZM140-80q-24 0-42-18t-18-42v-620h60v620h620v60H140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M440-160q-17 0-28.5-11.5T400-200v-240L161-745q-14-17-4-36t31-19h584q21 0 31 19t-4 36L560-440v240q0 17-11.5 28.5T520-160h-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M580-465 245-800h527q21 0 31 19t-4 36L580-465ZM813-61 560-314v114q0 17-11.5 28.5T520-160h-80q-17 0-28.5-11.5T400-200v-274L61-813l43-43 752 752-43 43Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M780-120H180q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18Zm-600-60h300v-342l300 342v-600H480v258L180-180Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M780-120H180q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18Zm-600-60h300v-342l300 342v-600H480v258L180-180Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M251-160q-88 0-149.5-61.5T40-371q0-75 52.5-127.5T220-551q75 0 127.5 48T400-380h60q0-83-61.5-153T225-611q25-82 97-135.5T481-800q112 0 189.5 82.5T748-522v24q74 0 123 48t49 121q0 69-50 119t-119 50H251Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M251-160q-88 0-149.5-61.5T40-371q0-81 50.5-137.5T217-579q18-94 92.5-157.5T481-800q111 0 189 81.5T748-522v24q75 0 123.5 48.5T920-329q0 69-50 119t-119 50H251Zm0-60h500q45 0 77-32t32-77q0-45-32-77t-77-32h-63v-84q0-88-59.5-153T481-740q-70 0-129 43.5T275-580q80 11 132 64t52 136h-60q0-63-44-102.5T248-522q-63 0-105.5 44T100-371q0 63 44 107t107 44Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M140-80q-24 0-42-18t-18-42v-599.125q0-23.948 18-41.912Q116-799 140-799h180l160-161 160 160.667h180q24 0 42 18.098 18 18.097 18 42.235v599q0 24-18 42t-42 18H140Zm0-60h680v-599H140v599Zm100-100v-399h480v399H240Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M140-80q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h180l160-160 160 160h180q24 0 42 18t18 42v600q0 24-18 42t-42 18H140Zm0-60h680v-600H140v600Zm100-100v-400h480v400H240Zm60-60h360v-280H300v280Zm180-139Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M40-80v-360h240v360H40Zm320 0v-360h240v360H360Zm320 0v-360h240v360H680Zm-260-60h120v-240H420v240ZM40-520v-360h240v360H40Zm320 0v-360h240v360H360Zm320 0v-360h240v360H680Zm-580-60h120v-240H100v240Zm640 0h120v-240H740v240Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M220-634h390v-96q0-54.167-37.882-92.083-37.883-37.917-92-37.917Q426-860 388-822.083 350-784.167 350-730h-60q0-79 55.606-134.5t134.5-55.5Q559-920 614.5-864.425T670-730v96h70q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634Zm260.168 354Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M220-634h390v-96q0-54.167-37.882-92.083-37.883-37.917-92-37.917Q426-860 388-822.083 350-784.167 350-730h-60q0-79 55.606-134.5t134.5-55.5Q559-920 614.5-864.425T670-730v96h70q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634Zm0 494h520v-434H220v434Zm260.168-140Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22ZM220-140v-434 434Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480.168-280Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22ZM220-80q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634h330v-96q0-78.85 55.606-134.425Q661.212-920 740.106-920T874.5-864.425Q930-808.85 930-730h-60q0-54-37.882-92-37.883-38-92-38Q686-860 648-822.083 610-784.167 610-730v96h130q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M220-140h520v-434H220v434Zm260.168-140Q512-280 534.5-302.031T557-355q0-30-22.668-54.5t-54.5-24.5Q448-434 425.5-409.5t-22.5 55q0 30.5 22.668 52.5t54.5 22ZM220-140v-434 434Zm0 60q-24.75 0-42.375-17.625T160-140v-434q0-24.75 17.625-42.375T220-634h330v-96q0-78.85 55.606-134.425Q661.212-920 740.106-920T874.5-864.425Q930-808.85 930-730h-60q0-54-37.882-92-37.883-38-92-38Q686-860 648-822.083 610-784.167 610-730v96h130q24.75 0 42.375 17.625T800-574v434q0 24.75-17.625 42.375T740-80H220Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"m256-120-42-42 196-196q24-24 32-44t8-59v-265l-90 90-42-42 162-162 162 162-42 42-90-90v265q0 39 8 59t32 44l196 196-42 42-224-224-224 224Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M682-160 446-396v-328L324-602l-43-43 195-195 195 195-43 43-122-122v303l218 218-42 43Zm-409 0-43-43 162-162 43 43-162 162Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M402-240v-60h59l121-139-121-141h-74l-71 366q-8 45-34 69.5T215-120q-41 0-68.5-24T119-204q0-27 15-43.5t39-16.5q21 0 34.5 12t13.5 32q0 11-4.5 20.5T204-184q4 2 8.5 3t9.5 1q13 0 22-12.5t13-32.5l69-355H200v-60h137l21-106q9-45 36-69.5t67-24.5q41 0 67.5 24t26.5 60q0 27-15 43.5T501-696q-20 0-34-11.5T453-738q0-10 4-19.5t10-15.5q-2-2-6-3.5t-8-1.5q-13 0-22.5 12T417-735l-18 95h189v60h-47l83 96 78-96h-48v-60h186v60h-58L662-439l120 139h58v60H654v-60h48l-80-93-82 93h48v60H402Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M479.825-478Q467-478 458.5-486.625T450-508v-346q0-12.75 8.675-21.375 8.676-8.625 21.5-8.625 12.825 0 21.325 8.625T510-854v346q0 12.75-8.675 21.375-8.676 8.625-21.5 8.625ZM480-118q-75 0-140.5-28.5t-114-77q-48.5-48.5-77-114T120-478q0-64 22.5-123.5T207-709q9-10 22-10.5t22.75 9.25Q260-702 258.5-689.5T249-667q-34 39-51.5 88.237Q180-529.527 180-478q0 125.357 87.321 212.679Q354.643-178 480-178t212.679-87.321Q780-352.643 780-478q0-53-17.5-101.5T711-668q-8.333-10.045-9.167-22.023Q701-702 709-710q10-10 24-9t23 12q42 48 63 107t21 122q0 75-28.5 140.5t-77 114q-48.5 48.5-114 77T480-118Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480.235-380Q522-380 551-409.235q29-29.236 29-71Q580-522 550.765-551q-29.236-29-71-29Q438-580 409-550.765q-29 29.236-29 71Q380-438 409.235-409q29.236 29 71 29Zm.031 300q-82.734 0-155.5-31.5t-127.266-86q-54.5-54.5-86-127.341Q80-397.681 80-480.5q0-82.819 31.5-155.659Q143-709 197.5-763t127.341-85.5Q397.681-880 480.5-880q82.819 0 155.659 31.5Q709-817 763-763t85.5 127Q880-563 880-480.266q0 82.734-31.5 155.5T763-197.684q-54 54.316-127 86Q563-80 480.266-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M480.235-380Q522-380 551-409.235q29-29.236 29-71Q580-522 550.765-551q-29.236-29-71-29Q438-580 409-550.765q-29 29.236-29 71Q380-438 409.235-409q29.236 29 71 29Zm.031 300q-82.734 0-155.5-31.5t-127.266-86q-54.5-54.5-86-127.341Q80-397.681 80-480.5q0-82.819 31.5-155.659Q143-709 197.5-763t127.341-85.5Q397.681-880 480.5-880q82.819 0 155.659 31.5Q709-817 763-763t85.5 127Q880-563 880-480.266q0 82.734-31.5 155.5T763-197.684q-54 54.316-127 86Q563-80 480.266-80Zm.234-60Q622-140 721-239.5t99-241Q820-622 721.188-721 622.375-820 480-820q-141 0-240.5 98.812Q140-622.375 140-480q0 141 99.5 240.5t241 99.5Zm-.5-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146 272q66 0 121.5-35.5T682-393H278q26 61 81 96.5T480-261Zm0 181q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146 272q66 0 121.5-35.5T682-393H278q26 61 81 96.5T480-261Zm0 181q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm0-400Zm0 340q142.375 0 241.188-98.812Q820-337.625 820-480t-98.812-241.188Q622.375-820 480-820t-241.188 98.812Q140-622.375 140-480t98.812 241.188Q337.625-140 480-140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146.174 116Q413-417 358.5-379.5T278-280h404q-25-63-79.826-100-54.826-37-122-37ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M626-533q22.5 0 38.25-15.75T680-587q0-22.5-15.75-38.25T626-641q-22.5 0-38.25 15.75T572-587q0 22.5 15.75 38.25T626-533Zm-292 0q22.5 0 38.25-15.75T388-587q0-22.5-15.75-38.25T334-641q-22.5 0-38.25 15.75T280-587q0 22.5 15.75 38.25T334-533Zm146.174 116Q413-417 358.5-379.5T278-280h404q-25-63-79.826-100-54.826-37-122-37ZM480-80q-83 0-156-31.5T197-197q-54-54-85.5-127T80-480q0-83 31.5-156T197-763q54-54 127-85.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 83-31.5 156T763-197q-54 54-127 85.5T480-80Zm0-400Zm0 340q142.375 0 241.188-98.812Q820-337.625 820-480t-98.812-241.188Q622.375-820 480-820t-241.188 98.812Q140-622.375 140-480t98.812 241.188Q337.625-140 480-140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M620-80v-95L310-330H120v-220h175l125-140v-190h220v220H474L340-510v129l280 139v-58h220v220H620Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M620-80v-95L310-330H120v-220h175l125-140v-190h220v220H474L340-510v129l280 139v-58h220v220H620ZM480-720h100v-100H480v100ZM180-390h100v-100H180v100Zm500 250h100v-100H680v100ZM530-770ZM230-440Zm500 250Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M140-80q-24 0-42-18t-18-42v-511q0-22 15-38.5t35-24.5l496-200 19 50-359 144h534q24 0 42 18t18 42v520q0 24-18 42t-42 18H140Zm0-60h680v-310H140v310Zm179.183-63Q360-203 388-231.183q28-28.183 28-69T387.817-369q-28.183-28-69-28T250-368.817q-28 28.183-28 69T250.183-231q28.183 28 69 28ZM140-510h520v-60h60v60h100v-150H140v150Zm0 370v-310 310Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M360-266h230q14 0 23.5-6t16.5-18l78-182q2-5 3.5-15t1.5-15v-24q0-14-6.5-20.5T686-553H472l29-138q2-8 0-15t-7-12l-21-22-161 174-8 16q-4 8-4 17v207q0 23 18 41.5t42 18.5ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M360-266h230q14 0 23.5-6t16.5-18l78-182q2-5 3.5-15t1.5-15v-24q0-14-6.5-20.5T686-553H472l29-138q2-8 0-15t-7-12l-21-22-161 174-8 16q-4 8-4 17v207q0 23 18 41.5t42 18.5ZM480-80q-82 0-155-31.5t-127.5-86Q143-252 111.5-325T80-480q0-83 31.5-156t86-127Q252-817 325-848.5T480-880q83 0 156 31.5T763-763q54 54 85.5 127T880-480q0 82-31.5 155T763-197.5q-54 54.5-127 86T480-80Zm0-60q142 0 241-99.5T820-480q0-142-99-241t-241-99q-141 0-240.5 99T140-480q0 141 99.5 240.5T480-140Zm0-340Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M232-318h336v-21q0-46-45-72.5T400-438q-78 0-123 26.5T232-339v21Zm168-175q35 0 57.5-22.5T480-573q0-35-22.5-57.5T400-653q-35 0-57.5 22.5T320-573q0 35 22.5 57.5T400-493ZM140-160q-24 0-42-18t-18-42v-520q0-24 18-42t42-18h520q24 0 42 18t18 42v215l160-160v410L720-435v215q0 24-18 42t-42 18H140Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M880-275 720-435v111L244-800h416q24 0 42 18t18 42v215l160-160v410ZM848-27 39-836l42-42L890-69l-42 42ZM159-800l561 561v19q0 24-18 42t-42 18H140q-24 0-42-18t-18-42v-520q0-24 18-42t42-18h19Zm73 482h336v-21q0-46-45-72.5T400-438q-78 0-123 26.5T232-339v21Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M313-409h247q14 0 23.5-10t9.5-24v-93l87 87v-227l-87 87v-94q0-14-9.5-23.5T560-716H313q-14 0-23.5 9.5T280-683v240q0 14 9.5 24t23.5 10ZM80-80v-740q0-24 18-42t42-18h680q24 0 42 18t18 42v520q0 24-18 42t-42 18H240L80-80Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M313-409h247q14.025 0 23.513-9.775Q593-428.55 593-443v-93l87 87v-227l-87 87v-94q0-14.025-9.487-23.513Q574.025-716 560-716H313q-14.025 0-23.513 9.487Q280-697.025 280-683v240q0 14.45 9.487 24.225Q298.975-409 313-409ZM80-80v-740q0-24 18-42t42-18h680q24 0 42 18t18 42v520q0 24-18 42t-42 18H240L80-80Zm134-220h606v-520H140v600l74-80Zm-74 0v-520 520Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M513-140H140q-24 0-42-18t-18-42v-540q0-24 18-42t42-18h694q24 0 42 18t18 42v246h-60v-246H140v540h373v60ZM395-297v-346l263 173-263 173ZM730-40l-5-48q-20-6-41-17.5T650-131l-42 20-35-54 38-30q-5-23-5-41.5t5-41.5l-38-30 35-55 42 20q13-12 34-24t41-18l5-49h60l6 49q20 6 41 18t34 24l42-20 35 55-38 30q5 23 5 41.5t-5 41.5l38 30-35 54-42-20q-13 14-34 25.5T796-88l-6 48h-60Zm30-95q44 0 73-29t29-73q0-44-29-73t-73-29q-44 0-73 29t-29 73q0 44 29 73t73 29Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M200-360v-240h160l200-200v640L360-360H200Zm420 48v-337q54 17 87 64t33 105q0 59-33 105t-87 63Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M200-360v-240h160l200-200v640L360-360H200Zm420 48v-337q54 17 87 64t33 105q0 59-33 105t-87 63ZM500-648 387-540H260v120h127l113 109v-337ZM378-480Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M560-131v-62q97-28 158.5-107.5T780-481q0-101-61-181T560-769v-62q124 28 202 125.5T840-481q0 127-78 224.5T560-131ZM120-360v-240h160l200-200v640L280-360H120Zm420 48v-337q55 17 87.5 64T660-480q0 57-33 104t-87 64Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M560-131v-62q97-28 158.5-107.5T780-481q0-101-61-181T560-769v-62q124 28 202 125.5T840-481q0 127-78 224.5T560-131ZM120-360v-240h160l200-200v640L280-360H120Zm420 48v-337q55 17 87.5 64T660-480q0 57-33 104t-87 64ZM420-648 307-540H180v120h127l113 109v-337Zm-94 168Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M775-480v-360h60v360h-60ZM286-80l-47-171q-55-35-87-95t-32-134q0-74 32-134.5t87-94.5l47-171h228l47 171q55 34 87 94.5T680-480q0 74-32 134t-87 95L514-80H286Zm114-180q92 0 156-64t64-156q0-92-64-156t-156-64q-92 0-156 64t-64 156q0 92 64 156t156 64Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M780-480v-360h60v360h-60ZM286-80l-47-171q-55-35-87-95t-32-134q0-74 32-134.5t87-94.5l47-171h228l47 171q55 34 87 94.5T680-480q0 74-32 134t-87 95L514-80H286Zm114-180q92 0 156-64t64-156q0-92-64-156t-156-64q-92 0-156 64t-64 156q0 92 64 156t156 64Zm-87-484q23-7 44.5-10.5T400-758q21 0 42.5 3.5T487-744l-18-76H331l-18 76Zm18 604h138l18-76q-23 6-44.5 9.5T400-203q-21 0-42.5-3.5T313-216l18 76Zm-18-680h174-174Zm18 680h-18 174-156Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M230-120q-63 0-106.5-43.5T80-270q0-63 43.5-106.5T230-420q63 0 106.5 43.5T380-270q0 63-43.5 106.5T230-120Zm501 0q-63 0-106.5-43.5T581-270q0-63 43.5-106.5T731-420q63 0 106.5 43.5T881-270q0 63-43.5 106.5T731-120ZM481-541q-63 0-106.5-43.5T331-691q0-63 43.5-106.5T481-841q63 0 106.5 43.5T631-691q0 63-43.5 106.5T481-541Z\"/></svg>",
	"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"48\" height=\"48\" viewBox=\"0 -960 960 960\"><path d=\"M230-120q-63 0-106.5-43.5T80-270q0-63 43.5-106.5T230-420q63 0 106.5 43.5T380-270q0 63-43.5 106.5T230-120Zm501 0q-63 0-106.5-43.5T581-270q0-63 43.5-106.5T731-420q63 0 106.5 43.5T881-270q0 63-43.5 106.5T731-120Zm-501.089-60Q267-180 293.5-206.411q26.5-26.412 26.5-63.5Q320-307 293.589-333.5q-26.412-26.5-63.5-26.5Q193-360 166.5-333.589q-26.5 26.412-26.5 63.5Q140-233 166.411-206.5q26.412 26.5 63.5 26.5Zm501 0Q768-180 794.5-206.411q26.5-26.412 26.5-63.5Q821-307 794.589-333.5q-26.412-26.5-63.5-26.5Q694-360 667.5-333.589q-26.5 26.412-26.5 63.5Q641-233 667.411-206.5q26.412 26.5 63.5 26.5ZM481-541q-63 0-106.5-43.5T331-691q0-63 43.5-106.5T481-841q63 0 106.5 43.5T631-691q0 63-43.5 106.5T481-541Zm-.089-60Q518-601 544.5-627.411q26.5-26.412 26.5-63.5Q571-728 544.589-754.5q-26.412-26.5-63.5-26.5Q444-781 417.5-754.589q-26.5 26.412-26.5 63.5Q391-654 417.411-627.5q26.412 26.5 63.5 26.5Zm.089-90Zm250 421Zm-501 0Z\"/></svg>",
}

var jsutil = `function d(idstr){return document.getElementById(idstr);}
function c(csstr){return document.getElementsByClassName(csstr);}
function h(html){var div = document.createElement('div');div.innerHTML=html;return div.firstChild;}
function submit(URL, PARAMTERS,newWindow){var temp_form = document.createElement("form");if(newWindow){temp_form.target = '_blank';}temp_form.action = URL;temp_form.method = "post";temp_form.style.display = "none";for (var item in PARAMTERS) {var opt = document.createElement("textarea");opt.name = item;opt.value = PARAMTERS[item];temp_form.appendChild(opt);}document.body.appendChild(temp_form);temp_form.submit();}
!function(e,t){"object"==typeof exports&&"undefined"!=typeof module?module.exports=t():"function"==typeof define&&define.amd?define(t):(e=e||self,function(){var n=e.Cookies,r=e.Cookies=t();r.noConflict=function(){return e.Cookies=n,r}}())}(this,function(){"use strict";var e={read:function(e){return e.replace(/(%[\dA-F]{2})+/gi,decodeURIComponent)},write:function(e){return encodeURIComponent(e).replace(/%(2[346BF]|3[AC-F]|40|5[BDE]|60|7[BCD])/g,decodeURIComponent)}};function t(e){for(var t=1;t<arguments.length;t++){var n=arguments[t];for(var r in n)e[r]=n[r]}return e}return function n(r,o){function i(e,n,i){if("undefined"!=typeof document){"number"==typeof(i=t({},o,i)).expires&&(i.expires=new Date(Date.now()+864e5*i.expires)),i.expires&&(i.expires=i.expires.toUTCString()),n=r.write(n,e),e=encodeURIComponent(e).replace(/%(2[346B]|5E|60|7C)/g,decodeURIComponent).replace(/[()]/g,escape);var c="";for(var u in i)i[u]&&(c+="; "+u,!0!==i[u]&&(c+="="+i[u].split(";")[0]));return document.cookie=e+"="+n+c}}return Object.create({set:i,get:function(t){if("undefined"!=typeof document&&(!arguments.length||t)){for(var n=document.cookie?document.cookie.split("; "):[],o={},i=0;i<n.length;i++){var c=n[i].split("="),u=c.slice(1).join("=");'"'===u[0]&&(u=u.slice(1,-1));try{var f=e.read(c[0]);if(o[f]=r.read(u,f),t===f)break}catch(e){}}return t?o[t]:o}},remove:function(e,n){i(e,"",t({},n,{expires:-1}))},withAttributes:function(e){return n(this.converter,t({},this.attributes,e))},withConverter:function(e){return n(t({},this.converter,e),this.attributes)}},{attributes:{value:Object.freeze(o)},converter:{value:Object.freeze(r)}})}(e,{path:"/"})});
function postfile(url,formdata,funcComplete,funcProgress) {
xmlhttp=null;
if(window.ActiveXObject){xmlhttp = new ActiveXObject("Microsoft.XMLHTTP");}else if (window.XMLHttpRequest) {xmlhttp = new XMLHttpRequest();}
if(xmlhttp==false){return false;}
xmlhttp.open("POST", url, true);
xmlhttp.onload = function(evt){funcComplete(evt.target.responseText);};
xmlhttp.onerror =  function(evt){funcProgress(-1);};
xmlhttp.upload.onprogress=function progressFunction(evt){funcProgress(evt.loaded/evt.total);}
xmlhttp.send(formdata);
}
function obj2urlparam(data){if(typeof(data) == 'undefined' || data == null || typeof(data) != 'object') {return '';}var urlp="";for(var k in data) {urlp += ((urlp.indexOf("=") != -1) ? "&" : "") + k + "=" + encodeURI(data[k]);}return urlp;}
function obj2formdata(data){if(typeof(data) == 'undefined' || data == null || typeof(data) != 'object') {return '';}var urlp=new FormData;for(var k in data) {urlp.append(k,data[k]);}return urlp;}
function post(url,arg,recvfunc) {
xmlhttp=null;
if (window.ActiveXObject) {xmlhttp = new ActiveXObject("Microsoft.XMLHTTP");}else if (window.XMLHttpRequest) {xmlhttp = new XMLHttpRequest();}
xmlhttp.onreadystatechange = function() {
if (xmlhttp.readyState == 4) {
if (xmlhttp.status == 200) {
recvfunc(xmlhttp.responseText);
}}};
if(xmlhttp==false){return false;}
xmlhttp.open("POST", url, true);
if(arg.constructor==FormData){
xmlhttp.send(arg);
}else{
xmlhttp.send(obj2formdata(arg));
}
}

function getCookie(name) {var arr, reg = new RegExp("(^| )"+name+"=([^;]*)(;|$)"); if(arr=document.cookie.match(reg)) { return unescape(arr[2]); } else { return null; } }
function setCookie(name,value,path,hour){if(path=="")path="/";if(hour==-1)hour=9999999; var exp = new Date(); exp.setTime(exp.getTime() + hour*60*60*1000); document.cookie = name + "="+ escape (value) + ";expires=" + exp.toGMTString()+";path="+path; }
function clearAllCookies(path){var cks=document.cookie.split(";");for(k in cks)setCookie(cks[k].split('=')[0],"",path,0);}
function setAllCookies(cookies){var cks=cookies.split(";");for(k in cks){var ckls=cks[k].split('=');setCookie(ckls[0],ckls[1],"/",365*24);}}

function getDPI() {
	var arrDPI = new Array;
	if (window.screen.deviceXDPI) {
	    arrDPI[0] = window.screen.deviceXDPI;
	    arrDPI[1] = window.screen.deviceYDPI;
	} else {
	    var tmpNode = document.createElement("DIV");
	    tmpNode.style.cssText = "width:1in;height:1in;position:absolute;left:0px;top:0px;z-index:99;visibility:hidden";
	    document.body.appendChild(tmpNode);
	    arrDPI[0] = parseInt(tmpNode.offsetWidth);
	    arrDPI[1] = parseInt(tmpNode.offsetHeight);
	    tmpNode.parentNode.removeChild(tmpNode);
	}
	return arrDPI;
}

function pxToMm (value) {
	var inch = value/this.getDPI()[0];
	var c_value = inch * 25.4;
	return c_value;
}
 
function mmToPx(value) {
	var inch = value/25.4;
	var c_value = inch*this.getDPI()[0];
	return c_value;
}

function pxToPt(value) {
	var inch = value/this.getDPI()[0];
	var c_value = inch * 25.4;
	return c_value/0.3528;
}
 
function ptToPx(value) {
	value=value*0.3528;
	var inch = value/25.4;
	var c_value = inch*this.getDPI()[0];
	return c_value;
}

function popmsg(sec,msg){
	var div=document.createElement('div');
	div.innerHTML=msg;
	div.style.backgroundColor='white';
	div.style.backgound='absolute';
	div.style.position='absolute';
	div.style.width=mmToPx(60);
	div.style.height=mmToPx(20);
	div.style.borderStyle='dashed';
	div.style.top=document.body.scrollTop+(window.innerHeight-parseInt(div.style.height))/2;
	div.style.left=(window.innerWidth-parseInt(div.style.width))/2;
	div.id="popmsgdiv";
	document.body.appendChild(div);
	setTimeout("var popmsgdiv=d('popmsgdiv');popmsgdiv.parentNode.removeChild(popmsgdiv);",sec*1000);
}

function openurl(url,target,postp){
	var form = document.createElement("form");
	document.body.appendChild(form);
	form.method = 'post';
	form.action = url;
	form.target=target;
	for(var key in postp){
		var ei = document.createElement("input");
		ei.setAttribute(key,postp[key]);
		ei.setAttribute("type","hidden");
	}
	form.submit();
}

`

// user agent
//var useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.75 Safari/537.36 Edg/100.0.1185.36"

var useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:136.0) Gecko/20100101 Firefox/136.0"

func InitLog() {
	log.SetFlags(log.Ldate | log.Ltime | log.LstdFlags)
	var loge error
	logf, loge = os.OpenFile(logroot+pana(os.Args[0])+".log", os.O_CREATE|os.O_WRONLY, 0666)
	dpr("open log file", loge, os.Args[0]+".log")
	if loge == nil {
		size, ske := logf.Seek(0, os.SEEK_END)
		if ske == nil {
			if size > GB {
				logf.Close()
				os.Rename(os.Args[0]+".log", os.Args[0]+nowfnt()+".log")
				logf, loge = os.OpenFile(os.Args[0]+".log", os.O_CREATE|os.O_WRONLY, 0666)
				dpr("open log file", loge, os.Args[0]+".log")
				if loge != nil {
					dpr("open log file error", os.Args[0]+".log")
				}
			}
			log.SetOutput(logf)
			log.Println("log start")
		}
	} else {
		dpr("log file", os.Args[0]+".log", "open log error", loge)
	}
}

func ChangeLogPath(path string) error {
	dpr("change log file to", path)
	var loge error
	if strings.LastIndexAny(path, "/\\") != -1 {
		mke := os.MkdirAll(path[:strings.LastIndexAny(path, "/\\")], 0666)
		if path[:strings.LastIndexAny(path, "/\\")] != "" && mke != nil {
			E(mke)
		}
	}
	if logf != nil {
		logf.Close()
	}
	log.SetFlags(log.Ldate | log.Ltime | log.LstdFlags)
	logf, loge = os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0666)
	if loge == nil {
		size, ske := logf.Seek(0, os.SEEK_END)
		if ske == nil {
			if size > GB {
				logf.Close()
				os.Rename(os.Args[0]+".log", os.Args[0]+nowfnt()+".log")
				logf, loge = os.OpenFile(os.Args[0]+".log", os.O_CREATE|os.O_WRONLY, 0666)
				gp("open log file", loge, os.Args[0]+".log")
				if loge != nil {
					dpr("open log file error", os.Args[0]+".log")
				}
			}
			log.SetOutput(logf)
			log.Println("log start")
		}
	} else {
		dpr("log file", path, "open error", loge)
	}
	return nil
}

var LogStackDeep int = 8
var LogStackLineEnd string = "" //\n or <<;
var warp_cnc_length_max int = 128

func E(as ...any) error {
	panic(string(zp("^", "error", sl(), true, as...)))
}

func e(as ...any) error {
	return errors.New(string(zp("^", "error", sl(), true, as...)))
}

var pbks s

// print for show;
func pr(aa ...any) {
	val := s(zp(",", "", "", true, aa...))
	fmt.Println(val)
}

// print no seporate
func prns(aa ...any) {
	fmt.Println(s(zp("", "", "", true, aa...)))
}

var printlevel int = 0 //2

// print debug;
func dpr(aa ...any) (rl string) {
	if printlevel <= 0 {
		rl := s(zp("^", "d", sl(), true, aa...))
		log.Println(rl)
	}
	return rl
}

// print infomation;
func ipr(aa ...any) (rl string) {
	if printlevel <= 1 {
		rl := s(zp("^", "i", sl(), true, aa...))
		log.Println(rl)
	}
	return rl
}

// print warning;
func wpr(aa ...any) (rl string) {
	if printlevel <= 2 {
		rl := s(zp("^", "w", sl(), true, aa...))
		log.Println(rl)
	}
	return rl
}

// print error;
func epr(aa ...any) (rl string) {
	if printlevel <= 3 {
		rl := s(zp("^", "e", sl(), true, aa...))
		log.Println(rl)
	}
	return rl
}

func spr(aa ...any) (rl string) {
	rl = s(zp("^", "", sl(), true, aa...))
	return rl
}

// print panic;
func ppr(aa ...any) (rl string) {
	if printlevel <= 4 {
		rl := s(zp("^", "p", sl(), true, aa...))
		log.Println(rl)
		panic(rl)
	}
	return rl
}

// not equal panic
func nep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) != 0 {
		E("not equal panic", string(srl), "!=", string(srl1))
	}
}

// equal panic
func ep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) == 0 {
		E("equal panic", string(srl), "==", string(srl1))
	}
}

// great panic
func gp(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) > 0 {
		E("great panic", string(srl), ">", string(srl1))
	}
}

// less panic
func lp(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) < 0 {
		E("less panic", string(srl), "<", string(srl1))
	}
}

// great equal panic
func gep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) >= 0 {
		E("great equal panic", string(srl), ">", string(srl1))
	}
}

// less equal panic
func lep(a any, bs ...any) {
	srl := zp("^", "", "", false, a)
	srl1 := zp("^", "", "", false, bs...)
	if bytes.Compare(srl, srl1) <= 0 {
		E("less equal panic", string(srl), "<", string(srl1))
	}
}

// print to string
func ps(fmtstr string, a ...any) string {
	return fmt.Sprintf(fmtstr, a...)
}

// list to any list
func ta(a ...any) []any {
	return a
}

// current stack multi line;
func sml(stackdeep ...int) s {
	var stackbs []byte
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackfiles [][]byte
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastnpos := strings.LastIndex(file, "/")
		if ok {
			sn := file
			if lastnpos != -1 {
				sn = file[strings.LastIndex(file[:lastnpos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					stackfiles = append(stackfiles, U1(fmt.Sprintf("%s[%d-%s]\n", file, line, funa)))
				} else {
					if len(stackfiles) == 0 || acmp(stackfiles[len(stackfiles)-1], "~") != 0 {
						stackfiles = append(stackfiles, U1("~"))
					}
					deep += 1
				}
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	stackbs = append(stackbs, U1("^file invoke sequence last => {\n")...)
	for i := len(stackfiles) - 1; i >= 0; i -= 1 {
		stackbs = append(stackbs, stackfiles[i]...)
	}
	stackbs = append(stackbs, U1(" } <= file invoke sequence first\n")...)
	return s(stackbs)
}

// stack func name;
func sfn(stackdeep ...int) s {
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastnpos := strings.LastIndex(file, "/")
		if ok {
			sn := file
			if lastnpos != -1 {
				sn = file[strings.LastIndex(file[:lastnpos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					if slia(funa, "./\\") != -1 {
						return funa[:slia(funa, "./\\")]
					} else {
						return funa
					}
				}
			}
		} else {
			break
		}
	}
	return ""
}

// stack one line;
func sl(stackdeep ...int) s {
	var deep int = 8
	if len(stackdeep) > 0 {
		if stackdeep[0] < 0 {
			deep = 99999
		} else {
			deep = stackdeep[0]
		}
	}
	var stackbs []byte
	prena := ""
	prefuna := ""
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastrspos := strings.LastIndex(file, "/")
		if ok {
			lan := file[lastrspos+1:]
			sn := file
			if lastrspos != -1 {
				sn = file[strings.LastIndex(file[:lastrspos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					if funa == prefuna {
						funa = ""
					} else {
						prefuna = funa
						funa = "-" + funa
					}
					if len(stackbs) == 0 {
						//stackbs = append(stackbs, []byte(fmt.Sprintf("[%s][%d]%s", nf(), line, sn))...)
						stackbs = append(stackbs, []byte(fmt.Sprintf("[%d%s]%s", line, funa, sn))...)
					} else {
						if s(prena) == s(file) {
							stackbs = append(stackbs, []byte(fmt.Sprintf(",%d%s", line, funa))...)
						} else {
							stackbs = append(stackbs, []byte(fmt.Sprintf("[%d%s]%s", line, funa, lan))...)
						}
					}
					prena = file
				} else {
					if zhs(stackbs, "~") == false {
						stackbs = append(stackbs, []byte("~")...)
					}
					deep += 1
				}
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	return s(stackbs)
}

// print stack line with message
func pl(args ...any) {
	var deep int = 8
	var stackbs []byte
	prena := ""
	prefuna := ""
	for i := 0; i < deep; i++ {
		pc, file, line, ok := runtime.Caller(i)
		lastrspos := strings.LastIndex(file, "/")
		if ok {
			lan := file[lastrspos+1:]
			sn := file
			if lastrspos != -1 {
				sn = file[strings.LastIndex(file[:lastrspos], "/")+1:]
			}
			if !(strings.HasSuffix(sn, "/testing.go")) && strings.HasSuffix(sn, ".s") == false {
				fc := runtime.FuncForPC(pc)
				funa := fc.Name()
				if slia(funa, "./") != -1 {
					funa = funa[slia(funa, "./")+1:]
				}
				if sn != "fmt/print.go" && (ssuf(sn, "/walog.go") == false || ssuf(sn, "/walog.go") && line > 691) {
					if funa == prefuna {
						funa = ""
					} else {
						prefuna = funa
						funa = "-" + funa
					}
					if len(stackbs) == 0 {
						//stackbs = append(stackbs, []byte(fmt.Sprintf("[%s][%d]%s", nf(), line, sn))...)
						stackbs = append(stackbs, []byte(fmt.Sprintf("[%d%s]%s", line, funa, sn))...)
					} else {
						if s(prena) == s(file) {
							stackbs = append(stackbs, []byte(fmt.Sprintf(",%d%s", line, funa))...)
						} else {
							stackbs = append(stackbs, []byte(fmt.Sprintf("[%d%s]%s", line, funa, lan))...)
						}
					}
					prena = file
				} else {
					if zhs(stackbs, "~") == false {
						stackbs = append(stackbs, []byte("~")...)
					}
					deep += 1
				}
			} else {
				deep += 1
			}
		} else {
			break
		}
	}
	args = append(args, s(stackbs))
	fmt.Println(args...)
}

func tnrep(a string) string {
	if UseUpperBool {
		switch a {
		case "int8":
			return "I1"
		case "int16":
			return "I2"
		case "int32":
			return "I4"
		case "int64":
			return "I8"
		case "uint8":
			return "U1"
		case "uint16":
			return "U2"
		case "uint32":
			return "U4"
		case "uint64":
			return "U8"
		case "float32":
			return "F4"
		case "float64":
			return "F8"
		case "[]int8":
			return "I1s"
		case "[]int16":
			return "I2s"
		case "[]int32":
			return "I4s"
		case "[]int64":
			return "I8s"
		case "[]uint8":
			return "U1s"
		case "[]uint16":
			return "U2s"
		case "[]uint32":
			return "U4s"
		case "[]uint64":
			return "U8s"
		case "[]float32":
			return "F4s"
		case "[]float64":
			return "F8s"
		case "[][]int8":
			return "I1d2"
		case "[][]int16":
			return "I2d2"
		case "[][]int32":
			return "I4d2"
		case "[][]int64":
			return "I8d2"
		case "[][]uint8":
			return "U1d2"
		case "[][]uint16":
			return "U2d2"
		case "[][]uint32":
			return "U4d2"
		case "[][]uint64":
			return "U8d2"
		case "[][]float32":
			return "F4d2"
		case "[][]float64":
			return "F8d2"
		case "[][][]int8":
			return "I1d3"
		case "[][][]int16":
			return "I2d3"
		case "[][][]int32":
			return "I4d3"
		case "[][][]int64":
			return "I8d3"
		case "[][][]uint8":
			return "U1d3"
		case "[][][]uint16":
			return "U2d3"
		case "[][][]uint32":
			return "U4d3"
		case "[][][]uint64":
			return "U8d3"
		case "[][][]float32":
			return "F4d3"
		case "[][][]float64":
			return "F8d3"
		case "[][][][]int8":
			return "I1d4"
		case "[][][][]int16":
			return "I2d4"
		case "[][][][]int32":
			return "I4d4"
		case "[][][][]int64":
			return "I8d4"
		case "[][][][]uint8":
			return "U1d4"
		case "[][][][]uint16":
			return "U2d4"
		case "[][][][]uint32":
			return "U4d4"
		case "[][][][]uint64":
			return "U8d4"
		case "[][][][]float32":
			return "F4d4"
		case "[][][][]float64":
			return "F8d4"
		case "string":
			return "Str"
		case "[]string":
			return "Strs"
		case "[][]string":
			return "Strd2"
		case "[][][]string":
			return "Strd3"
		case "[][][][]string":
			return "Strd4"
		}
	}
	return a
}

// bytes print for slice
func zpsli[T any](a any) (out U1) {
	switch av := a.(type) {
	case []T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte(as(bv))...)
		}
		out = append(out, []byte("}")...)
	case [][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte(as(cv))...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte(as(dv))...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte("{")...)
					for ei, ev := range dv {
						if ei > 0 {
							out = append(out, []byte(",")...)
						}
						out = append(out, []byte(as(ev))...)
					}
					out = append(out, []byte("}")...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	default:
		return U1(fmt.Sprintf("%#v", a))
	}
	return out
}

func zpslis[T Bytes](a any) (out U1) {
	switch av := a.(type) {
	case []T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte(senq(s(bv)))...)
		}
		out = append(out, []byte("}")...)
	case [][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte(senq(s(cv)))...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte(senq(s(dv)))...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][][]T:
		out = append(out, []byte(tnrep(reflect.TypeOf(av).String())+"{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte("{")...)
					for ei, ev := range dv {
						if ei > 0 {
							out = append(out, []byte(",")...)
						}
						out = append(out, []byte(senq(s(ev)))...)
					}
					out = append(out, []byte("}")...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	default:
		return U1(fmt.Sprintf("%#v", a))
	}
	return out
}

var UseUpperBool = false

// bytes print format;
func zp(sep, tag, ed string, praddr bool, as ...any) []byte {
	var spr []byte
	if tag != "" {
		spr = append(spr, U1(tag+sep)...)
	}
	prvi := 0
	for _, a := range as {
		switch av := a.(type) {
		case bool:
			if UseUpperBool {
				if av {
					spr = append(spr, []byte("True"+sep)...)
				} else {
					spr = append(spr, []byte("False"+sep)...)
				}
			} else {
				spr = append(spr, []byte(fmt.Sprintf("%t"+sep, a.(bool)))...)
			}
		case string:
			if len(spr) > 0 && spr[len(spr)-1] == '\n' && len(av) > 0 && av[0] == '\n' {
				spr = append(spr, []byte(fmt.Sprintf("%s"+sep, av[1:]))...)
			} else {
				spr = append(spr, []byte(fmt.Sprintf("%s"+sep, a.(string)))...)
			}
		case []string:
			spr = append(spr, zpslis[string](a)...)
		case [][]string:
			spr = append(spr, zpslis[string](a)...)
		case [][][]string:
			spr = append(spr, zpslis[string](a)...)
		case [][][][]string:
			spr = append(spr, zpslis[string](a)...)
		case int:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int)))...)
		case uint:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint)))...)
		case []int:
			spr = append(spr, zpsli[int](a)...)
		case [][]int:
			spr = append(spr, zpsli[int](a)...)
		case [][][]int:
			spr = append(spr, zpsli[int](a)...)
		case [][][][]int:
			spr = append(spr, zpsli[int](a)...)
		case []uint:
			spr = append(spr, zpsli[uint](a)...)
		case [][]uint:
			spr = append(spr, zpsli[uint](a)...)
		case [][][]uint:
			spr = append(spr, zpsli[uint](a)...)
		case [][][][]uint:
			spr = append(spr, zpsli[uint](a)...)
		case int8:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int8)))...)
		case int16:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int16)))...)
		case int32:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int32)))...)
		case int64:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(int64)))...)
		case uint8:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint8)))...)
		case uint16:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint16)))...)
		case uint32:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint32)))...)
		case uint64:
			spr = append(spr, []byte(fmt.Sprintf("%d"+sep, a.(uint64)))...)
		case float32:
			spr = append(spr, []byte(f4s(a.(float32))+sep)...)
		case float64:
			spr = append(spr, []byte(Fs(a.(float64))+sep)...)
		case []int8, [][]int8, [][][]int8, [][][][]int8:
			spr = append(spr, zpsli[int8](a)...)
		case []int16, [][]int16, [][][]int16, [][][][]int16:
			spr = append(spr, zpsli[int16](a)...)
		case []int32, [][]int32, [][][]int32, [][][][]int32:
			spr = append(spr, zpsli[int32](a)...)
		case []int64, [][]int64, [][][]int64, [][][][]int64:
			spr = append(spr, zpsli[int64](a)...)
		case []uint8, [][]uint8, [][][]uint8, [][][][]uint8:
			spr = append(spr, zpsli[uint8](a)...)
		case []uint16, [][]uint16, [][][]uint16, [][][][]uint16:
			spr = append(spr, zpsli[uint16](a)...)
		case []uint32, [][]uint32, [][][]uint32, [][][][]uint32:
			spr = append(spr, zpsli[uint32](a)...)
		case []uint64, [][]uint64, [][][]uint64, [][][][]uint64:
			spr = append(spr, zpsli[uint64](a)...)
		case []float32, [][]float32, [][][]float32, [][][][]float32:
			spr = append(spr, zpsli[float32](a)...)
		case []float64, [][]float64, [][][]float64, [][][][]float64:
			spr = append(spr, zpsli[float64](a)...)
		case error:
			spr = append(spr, []byte("error{"+a.(error).Error()+"}"+sep)...)
		case time.Time:
			spr = append(spr, []byte(fmt.Sprintf("%s"+sep, a.(time.Time).Format(time.RFC3339Nano)))...)
		case uintptr:
			spr = append(spr, []byte(fmt.Sprintf("%0x"+sep, av))...)
		default:
			if praddr == false {
				spr = append(spr, []byte(fmt.Sprintf("%#v"+sep, a))...)
			} else {
				spr = append(spr, []byte(fmt.Sprintf("#%p%#v"+sep, a, a))...)
			}
		}
		curcnlen := scl(s(spr))
		if curcnlen-prvi >= warp_cnc_length_max {
			if spr[len(spr)-1] != '\n' {
				spr = append(spr, '\n')
			}
		}
		prvi = curcnlen
	}
	if ed != "" {
		if bytes.HasSuffix(spr, U1("\n")) {
			spr = ztrr(spr, "\r\n")
		}
		if bytes.HasSuffix(spr, U1(sep)) {
			spr = append(spr, U1(ed)...)
		} else {
			spr = append(spr, U1(sep+ed)...)
		}
	}
	if len(spr) > 0 {
		if bytes.HasSuffix(spr, U1(sep)) {
			spr = spr[:len(spr)-len(sep)]
		}
		if bytes.HasSuffix(spr, U1("\n")) {
			spr = ztrr(spr, "\r\n")
		}
	}
	return spr
}

func logStrRepeat(b byte, n int) string {
	if LogStackLineEnd != "\n" {
		return ""
	}
	bs := []byte{}
	for i := 0; i < n; i += 1 {
		bs = append(bs, b)
	}
	return string(bs)
}

const (
	KB   = 1024
	MB   = 1024 * 1024
	GB   = 1024 * 1024 * 1024
	TB   = 1024 * 1024 * 1024 * 1024
	PB   = 1024 * 1024 * 1024 * 1024 * 1024
	EB   = 1024 * 1024 * 1024 * 1024 * 1024 * 1024
	sec  = time.Second
	ms   = time.Millisecond
	Ms   = time.Microsecond
	ns   = time.Nanosecond
	Dsec = time.Second
	D1s  = 1 * time.Second
	D2s  = 2 * time.Second
	D4s  = 4 * time.Second
	D8s  = 8 * time.Second
	D16s = 16 * time.Second
	D32s = 32 * time.Second
	D1m  = 60 * time.Second
	D2m  = 2 * 60 * time.Second
	D4m  = 4 * 60 * time.Second
	D8m  = 8 * 60 * time.Second
	D16m = 16 * 60 * time.Second
	D32m = 32 * 60 * time.Second
	D1h  = 3600 * time.Second
	D2h  = 2 * 3600 * time.Second
	D4h  = 4 * 3600 * time.Second
	D8h  = 8 * 3600 * time.Second
	D16h = 16 * 3600 * time.Second
	D32h = 32 * 3600 * time.Second
	D64h = 64 * 3600 * time.Second
)

type Int interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Uint interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

type Float interface {
	~float32 | ~float64
}

type Bytes interface {
	~string | ~[]byte
}

type Sortable interface {
	~string | ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

// path seporator
var PS string = "/"
var LocalTimezoneSecs, LocalTimezoneNano uint64

// html to text var
var speccharls = []string{"&aacute;", "&acirc;", "&acute;", "&aelig;", "&agrave;", "&alefsym;", "&alpha;", "&amp;", "&and;", "&ang;", "&aring;", "&asymp;", "&atilde;", "&auml;", "&bdquo;", "&beta;", "&brvbar;", "&bull;", "&cap;", "&ccedil;", "&cedil;", "&cent;", "&chi;", "&circ;", "&clubs;", "&cong;", "&copy;", "&crarr;", "&cup;", "&curren;", "&dagger;", "&darr;", "&deg;", "&delta;", "&diams;", "&divide;", "&eacute;", "&ecirc;", "&egrave;", "&empty;", "&emsp;", "&ensp;", "&epsilon;", "&equiv;", "&eta;", "&eth;", "&euml;", "&exist;", "&fnof;", "&forall;", "&frac12;", "&frac14;", "&frac34;", "&frasl;", "&gamma;", "&ge;", "&gt;", "&harr;", "&hearts;", "&hellip;", "&iacute;", "&icirc;", "&iexcl;", "&igrave;", "&image;", "&infin;", "&int;", "&iota;", "&iquest;", "&isin;", "&iuml;", "&kappa;", "&lambda;", "&laquo;", "&larr;", "&lceil;", "&ldquo;", "&le;", "&lfloor;", "&lowast;", "&loz;", "&lrm;", "&lsaquo;", "&lsquo;", "&lt;", "&macr;", "&mdash;", "&micro;", "&middot;", "&minus;", "&mu;", "&nabla;", "&nbsp;", "&ndash;", "&ne;", "&ni;", "&not;", "&notin;", "&nsub;", "&ntilde;", "&nu;", "&oacute;", "&ocirc;", "&oelig;", "&ograve;", "&oline;", "&omega;", "&omicron;", "&oplus;", "&or;", "&ordf;", "&ordm;", "&oslash;", "&otilde;", "&otimes;", "&ouml;", "&para;", "&part;", "&permil;", "&perp;", "&phi;", "&pi;", "&piv;", "&plusmn;", "&pound;", "&prime;", "&prod;", "&prop;", "&psi;", "&quot;", "&radic;", "&raquo;", "&rarr;", "&rceil;", "&rdquo;", "&real;", "&reg;", "&rfloor;", "&rho;", "&rsaquo;", "&rsquo;", "&sbquo;", "&scaron;", "&sdot;", "&sect;", "&shy;", "&sigma;", "&sigmaf;", "&sim;", "&spades;", "&sub;", "&sube;", "&sum;", "&sup1;", "&sup2;", "&sup3;", "&sup;", "&supe;", "&szlig;", "&tau;", "&there4;", "&theta;", "&thetasym;", "&thinsp;", "&thorn;", "&tilde;", "&times;", "&trade;", "&uacute;", "&uarr;", "&ucirc;", "&ugrave;", "&uml;", "&upsih;", "&upsilon;", "&uuml;", "&weierp;", "&xi;", "&yacute;", "&yen;", "&yuml;", "&zeta;", "&zwj;", "&zwnj;", "&lang;", "&rang;", "&apos;", "&euro;", "&rlm;"}
var spechar_sym = []string{"á", "â", "´", "æ", "à", "ℵ", "α", "&", "∧", "∠", "å", "≈", "ã", "ä", "„", "β", "¦", "•", "∩", "ç", "¸", "¢", "χ", "ˆ", "♣", "≅", "©", "↵", "∪", "¤", "†", "↓", "°", "δ", "♦", "÷", "é", "ê", "è", "∅", " ", " ", "ε", "≡", "η", "ð", "ë", "∃", "ƒ", "∀", "½", "¼", "¾", "⁄", "γ", "≥", ">", "↔", "♥", "…", "í", "î", "¡", "ì", "ℑ", "∞", "∫", "ι", "¿", "∈", "ï", "κ", "λ", "«", "←", "⌈", "“", "≤", "⌊", "∗", "◊", "‎", "‹", "‘", "<", "¯", "—", "µ", "·", "−", "μ", "∇", " ", "–", "≠", "∋", "¬", "∉", "⊄", "ñ", "ν", "ó", "ô", "œ", "ò", "‾", "ω", "ο", "⊕", "∨", "ª", "º", "ø", "õ", "⊗", "ö", "¶", "∂", "‰", "⊥", "φ", "π", "ϖ", "±", "£", "′", "∏", "∝", "ψ", "\"", "√", "»", "→", "⌉", "”", "ℜ", "®", "⌋", "ρ", "›", "’", "‚", "š", "⋅", "§", "­", "σ", "ς", "∼", "♠", "⊂", "⊆", "∑", "¹", "²", "³", "⊃", "⊇", "ß", "τ", "∴", "θ", "ϑ", " ", "þ", "˜", "×", "™", "ú", "↑", "û", "ù", "¨", "ϒ", "υ", "ü", "℘", "ξ", "ý", "¥", "ÿ", "ζ", "‍", "‌", "⟨", "⟩", "'", "€", "‏"}
var specialcharmap sync.Map
var MAXHTMLNAMETAG int = 6

// path seporate symbol;
func init() {
	convtradinit()

	_, offset := time.Now().Zone()
	LocalTimezoneSecs = uint64(offset)
	if fie("LocalTimezoneSecs") {
		LocalTimezoneSecs = su(s(fir("LocalTimezoneSecs")))
	}
	LocalTimezoneNano = LocalTimezoneSecs * 1000000000
	rand.Seed(time.Now().Unix())
	pl := os.Getenv("WalogPrintLevel")
	if len(pl) > 0 {
		plevel := sI(pl)
		printlevel = plevel
	}
	log.SetFlags(log.Lmicroseconds | log.Ldate | log.Ltime)
	logroot = apdi()
	if Irndn(2) == 0 {
		uagent = sra(uagent, "135", Is(35+Irndn(100)))
	} else {
		uagent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/100.0.4896.75 Safari/537.36 Edg/100.0.1185.36"
		uagent = sra(uagent, "237", Is(5+Irndn(300)))
		uagent = sra(uagent, "38", Is(5+Irndn(100)))
	}
	// 仅仅显示时打印为\比较好,程序中固定路径都写为/;
	if runtime.GOOS == "windows" {
		PS = "\\"
	} else {
		PS = "/"
	}
	loadcncm()
	//html to text init
	for i := 0; i < len(speccharls); i++ {
		specialcharmap.Store(string(speccharls[i]), string(spechar_sym[i]))
		if len(speccharls[i]) > MAXHTMLNAMETAG {
			MAXHTMLNAMETAG = len(speccharls[i])
		}
	}

}

// system path standard;
func ToOSPath(pa s) s {
	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(pa, PS)
}

func setlogroot(pa s) {
	logroot = pa
}

// is path dir;
func isdi(pa s) bool {
	if len(pa) > 0 && (die(pa) || pa[len(pa)-1] == '/' || pa[len(pa)-1] == '\\') {
		return true
	}
	return false
}

func islink(a any) bool {
	switch v := a.(type) {
	case string:
		st := pastat(v)
		if st != nil && st.Mode() == os.ModeSymlink {
			return true
		}
	case []byte:
		st := pastat(s(v))
		if st != nil && st.Mode() == os.ModeSymlink {
			return true
		}
	case fs.FileInfo:
		if v.Mode() == os.ModeSymlink {
			return true
		}
	case fs.DirEntry:
		if v.Type() == os.ModeSymlink {
			return true
		}
	}
	return false
}

// uint64 to hex string;
func uh(v u8) string {
	return fmt.Sprintf("%016X", v)
}

func ah(a any) string {
	switch v := a.(type) {
	case int:
		return fmt.Sprintf("%x", int64(v))
	case uint:
		return fmt.Sprintf("%x", uint64(v))
	case int8:
		return fmt.Sprintf("%x", int64(v))
	case int16:
		return fmt.Sprintf("%x", int64(v))
	case int32:
		return fmt.Sprintf("%x", int64(v))
	case int64:
		return fmt.Sprintf("%x", int64(v))
	case uint8:
		return fmt.Sprintf("%x", uint64(v))
	case uint16:
		return fmt.Sprintf("%x", uint64(v))
	case uint32:
		return fmt.Sprintf("%x", uint64(v))
	case uint64:
		return fmt.Sprintf("%x", uint64(v))
	case float32:
		return fmt.Sprintf("%x", math.Float32bits(v))
	case float64:
		return fmt.Sprintf("%x", math.Float64bits(v))
	case bool:
		if v {
			return fmt.Sprintf("%x", 1)
		} else {
			return fmt.Sprintf("%x", 0)
		}
	case []byte:
		return hex.EncodeToString(v)
	case string:
		return hex.EncodeToString(U1(v))
	default:
		E("unknow type:" + tn(a))
	}
	return ""
}

// strings prefix same length
func spsame(s1, s2 string) (same int) {
	m := min(len(s1), len(s2))
	for i := 0; i < m; i += 1 {
		if s1[i] == s2[i] {
			same += 1
		} else {
			break
		}
	}
	return same
}

// string to uint64;
func su(v string) (uv u8) {
	uv, _ = strconv.ParseUint(s(v), 10, 64)
	return uv
}

// string bytes to uint32;
func szu4(v U1) (r u4) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u4(uv)
}

// string bytes to uint16;
func szu2(v U1) (r u2) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u2(uv)
}

// string to uint8;
func suu(v string) (r u1) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u1(uv)
}

// string bytes to uint8;
func szuu(v U1) (r u1) {
	uv, _ := strconv.ParseUint(s(v), 10, 64)
	return u1(uv)
}

// int64 to sting;
func ds(v any) string {
	return strconv.FormatInt(nd(v), 10)
}

// int64 to sting;
func dsz(v any) []byte {
	return U1(ds(v))
}

// int64 to fix length sting;
func dfs(v any, n int) string {
	return fmt.Sprintf("%0"+Is(n)+"d", v)
}

// int64 to sting;
func d4s(v any) string {
	return strconv.FormatInt(nd4d(v), 10)
}

// int32 to sting;
func d4sz(v any) []byte {
	return U1(d4s(v))
}

// int64 to sting;
func d2s(v any) string {
	return strconv.FormatInt(nd2d(v), 10)
}

// int16 to sting;
func d2sz(v any) []byte {
	return U1(d2s(v))
}

// int64 to sting;
func dds(v any) string {
	return strconv.FormatInt(nddd(v), 10)
}

// int8 to sting;
func ddsz(v any) []byte {
	return U1(dds(v))
}

// uint64 to sting;
func usz(v u8) []byte {
	return U1(us(v))
}

// uint64 to string;
func us(v any) string {
	return strconv.FormatUint(nu(v), 10)
}

// uint64 to hex string;
func uhs(v any) string {
	return strconv.FormatUint(nu(v), 16)
}

// uint16 to sting;
func u2sz(v u2) []byte {
	return U1(u2s(v))
}

// string to int64;
func sd(v string) (uv i8) {
	uv, _ = strconv.ParseInt(v, 10, 64)
	return uv
}

// string to int64;
func szd(v []byte) (uv i8) {
	uv, _ = strconv.ParseInt(s(v), 10, 64)
	return uv
}

// string to int64;
func szu(v []byte) (uv u8) {
	uv, _ = strconv.ParseUint(s(v), 10, 64)
	return uv
}

// string to int64;
func sd4(v string) (r i4) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return i4(uv)
}

// string bytes to int64;
func szd4(v U1) (r i4) {
	uv, _ := strconv.ParseInt(s(v), 10, 64)
	return i4(uv)
}

// string to int64;
func sd2(v string) (r i2) {
	uv, _ := strconv.ParseInt(v, 10, 64)
	return i2(uv)
}

// string bytes to int64;
func szd2(v U1) (r i2) {
	uv, _ := strconv.ParseInt(s(v), 10, 64)
	return i2(uv)
}

// string to int64;
func sdd(v string) (r i1) {
	return i1(v[0])
}

// string bytes to int8;
func szdd(v []byte) (out i1) {
	uv, _ := strconv.ParseInt(s(v), 10, 64)
	return i1(uv)
}

// prefix float;
func preFsz(av any) U1 {
	var v U1
	switch av.(type) {
	case string:
		v = U1(av.(string))
	case U1:
		v = av.(U1)
	default:
		return nil
	}
	b := U1{}
	i := 0
	if len(v) > 0 && v[0] == '-' {
		b = append(b, v[0])
		i += 1
	} else if len(v) > 0 && v[0] == '+' {
		b = append(b, v[0])
		i += 1
	}
	bdot := false
	be := false
	besign := false
	for ; i < len(v); i += 1 {
		if bdot == false && uuisd(v[i]) {
			b = append(b, v[i])
		} else if bdot == true && uuisd(v[i]) {
			b = append(b, v[i])
		} else if bdot == false && v[i] == '.' && i+1 < len(v) && uuisd(v[i+1]) {
			bdot = true
			b = append(b, v[i])
		} else if be == false && (v[i] == 'e' || v[i] == 'E') && i+1 < len(v) && uuisd(v[i+1]) {
			be = true
			b = append(b, v[i])
		} else if be == true && besign == false && (v[i] == '-' || v[i] == '+') && i+1 < len(v) && uuisd(v[i+1]) {
			besign = true
			b = append(b, v[i])
		} else {
			break
		}
	}
	return b
}

// float64 to string to bytes;
func fsz(v any) U1 {
	return []byte(Fs(v))
}

// float64 to string;16位最高9007199254740992,以上单数变双数;
func Fs(v any) string {
	return strconv.FormatFloat(nF(v), 'g', 16, 64)
}

// float64 to fix length string;
func ffs(v any, n int) string {
	if n > 16 {
		n = 16
	}
	return fmt.Sprintf("%0"+Is(n)+"g", v)
}

// float32 to uint32 bits
func f4u4bit(v f4) (out u4) {
	return math.Float32bits(v)
}

// float64 to uint64 bits
func fub(v f8) (out u8) {
	return math.Float64bits(v)
}

// float32 to fix length string;
func f4fs(v any, n int) string {
	if n > 7 {
		n = 7
	}
	return fmt.Sprintf("%0"+Is(n)+"g", v)
}

func numfs(a any, n int) s {
	switch a.(type) {
	case int:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int8:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int16:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int32:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case int64:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint8:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint16:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint32:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case uint64:
		return fmt.Sprintf("%0"+Is(n)+"d", a)
	case float32:
		return fmt.Sprintf("%0"+Is(n)+"g", a)
	case float64:
		return fmt.Sprintf("%0"+Is(n)+"g", a)
	default:
		E("type error", tn(a), a)
	}
	return ""
}

// string to float64; science format:1.324324e234; pow format: 1.234324p32432.3241324
func sf(v s) (fv f8) {
	fv, _ = strconv.ParseFloat(s(v), 64)
	return fv
}
func szf(v U1) (fv f8) {
	fv, _ = strconv.ParseFloat(s(v), 64)
	return fv
}

// string decode c string
func sdec(v string) (out string) {
	oz := []byte{}
	for i := 0; i < len(v); i += 1 {
		if v[i] == '\\' {
			switch v[i+1] {
			case '\\':
				oz = append(oz, '\\')
				i += 1
			case 'r':
				oz = append(oz, '\r')
				i += 1
			case 'n':
				oz = append(oz, '\n')
				i += 1
			case 't':
				oz = append(oz, '\t')
				i += 1
			case '"':
				oz = append(oz, '\'')
				i += 1
			case 'x':
				oz = append(oz, huu(v[i+1:i+3]))
				i += 3
			case 'u':
				oz = append(oz, sz([]rune{hd4(v[i+1 : i+5])})...)
				i += 5
			default:
				E("error c string slash code")
			}
		} else {
			oz = append(oz, v[i])
		}
	}
	return s(oz)
}

// string encode to c string
func senc(v string) (out string) {
	oz := []byte{}
	for i := 0; i < len(v); i += 1 {
		switch v[i] {
		case '\\':
			oz = append(oz, U1("\\\\")...)
		case '\r':
			oz = append(oz, U1("\\r")...)
		case '\n':
			oz = append(oz, U1("\\n")...)
		case '\t':
			oz = append(oz, U1("\\t")...)
		case '"':
			oz = append(oz, U1("\\\"")...)
		default:
			if v[i] < 32 {
				oz = append(oz, U1("\\x"+uuh(v[i]))...)
			} else if v[i] == 127 {
				oz = append(oz, U1("\\x"+uuh(v[i]))...)
			} else {
				oz = append(oz, v[i])
			}
		}
	}
	return s(oz)
}

// string bytes to float32;
func szf4(v U1) (f4v f4) {
	fv, _ := strconv.ParseFloat(s(v), 64)
	return f4(fv)
}

// string bytes to int;
func szI(v U1) (uv I) {
	b := apreI(s(v))
	uv2, _ := strconv.ParseInt(s(b), 10, 64)
	return I(uv2)
}

// prefix integer;
func apreI(av any) U1 {
	var v U1
	switch av.(type) {
	case string:
		v = U1(av.(string))
	case []byte:
		v = U1(av.(U1))
	default:
		return nil
	}
	b := U1{}
	i := 0
	if len(v) > 0 && v[0] == '-' {
		b = append(b, v[0])
		i += 1
	} else if len(v) > 0 && v[0] == '+' {
		b = append(b, v[0])
		i += 1
	}
	for ; i < len(v); i += 1 {
		if uuisd(v[i]) {
			b = append(b, v[i])
		} else {
			break
		}
	}
	return b
}

// float64 align round string;
func fars(v float64, dotleftn, dotrightn int) string {
	if dotleftn > 16 {
		dotleftn = 16
	}
	if dotrightn > 16 {
		dotrightn = 16
	}
	if math.Abs(v) >= math.Pow(10, f8(dotleftn)) {
		return fmt.Sprintf("%."+strconv.Itoa(dotrightn)+"g", v)
	} else {
		nn := I(math.Log10(v))
		if nn < 0 {
			nn = 0
		}
		if nn < dotleftn-1 {
			return fmt.Sprintf("%0"+Is(dotleftn-1-nn)+"d%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", 0, v)
		} else {
			return fmt.Sprintf("%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", v)
		}
	}
}

// float4 align round string;
func f4ars(v float32, dotleftn, dotrightn int) string {
	if dotleftn > 7 {
		dotleftn = 7
	}
	if dotrightn > 7 {
		dotrightn = 7
	}
	if math.Abs(f8(v)) >= math.Pow(10, f8(dotleftn)) {
		return fmt.Sprintf("%."+strconv.Itoa(dotrightn)+"g", v)
	} else {
		nn := I(math.Log10(f8(v)))
		if nn < 0 {
			nn = 0
		}
		if nn < dotleftn-1 {
			return fmt.Sprintf("%0"+Is(dotleftn-1-nn)+"d%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", 0, v)
		} else {
			return fmt.Sprintf("%0"+Is(dotleftn)+"."+strconv.Itoa(dotrightn)+"f", v)
		}
	}
}

// float64 round to string;16位最高9007199254740992,以上单数变双数;
func frs(v float64, roundn int) string {
	if roundn > 16 {
		roundn = 16
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"g", v)
}

func fround(v float64, roundn int) string {
	if roundn > 16 {
		roundn = 16
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"f", v)
}

// float32 round to string;
func f4rs(v float32, roundn int) string {
	if roundn > 7 {
		roundn = 7
	}
	return fmt.Sprintf("%."+strconv.Itoa(roundn)+"g", v)
}

func fcmp(v1, v2 float64) int {
	dv := v1 - v2
	if math.Abs(dv) < math.Abs((v1+v2)/1e16) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func f4cmp(v1, v2 float32) int {
	dv := v1 - v2
	if math.Abs(f8(dv)) < math.Abs(f8(v1+v2)/1e7) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func fcmpn(v1, v2 float64, n int) int {
	if n > 16 {
		n = 16
	}
	dv := v1 - v2
	if math.Abs(dv) < math.Abs((v1+v2)/math.Pow10(n)) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func f4cmpn(v1, v2 float32, n int) int {
	if n > 7 {
		n = 7
	}
	dv := v1 - v2
	if math.Abs(f8(dv)) < math.Abs(f8(v1+v2)/math.Pow10(n)) {
		return 0
	} else if dv < 0 {
		return -1
	} else {
		return 1
	}
}

func fzcmp(v1, v2 U1) int {
	return fcmp(zf(v1), zf(v2))
}

func f4zcmp(v1, v2 U1) int {
	return f4cmp(zf4(v1), zf4(v2))
}

type keyvaler interface {
	Get(U1) (U1, bool)
	Ceiling(U1) keyvaliter
	Floor(U1) keyvaliter
}
type keyvaliter interface {
	Next() bool
	Prev() bool
	Key() U1
	Val() U1
}

// float get range from keyvaler;
func kvgr(kv keyvaler, prestr, vmin, vmax s) (keys, vals []U1) {
	//返回是最小在前面
	if fcmp(sf(vmin), sf(vmax)) == 0 {
		key := U1(prestr + s(sfz(vmin)))
		val, bok := kv.Get(key)
		if bok {
			keys = append(keys, key)
			vals = append(vals, val)
		}
		return
	} else if vmax != "" {
		//浮点字节升序排序：正数小于负数；正数部份小正数小于大正数；负数部份大负数小于小负数；0最小在最前面；
		if sf(vmax) < 0 {
			it := kv.Ceiling(U1(prestr + s(sfz(vmax))))
			for it.Next() { //大的负数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			for i := 0; i < len(keys)/2; i += 1 {
				if len(keys)%2 == 0 {
					keys[i], keys[len(keys)/2+i] = keys[len(keys)/2+i], keys[i]
					vals[i], vals[len(vals)/2+i] = vals[len(vals)/2+i], vals[i]
				} else {
					keys[i], keys[len(keys)/2+1+i] = keys[len(keys)/2+1+i], keys[i]
					vals[i], vals[len(vals)/2+1+i] = vals[len(vals)/2+1+i], vals[i]
				}
			}
		} else {
			it := kv.Ceiling(U1(prestr + s(fz(math.MaxFloat64))))
			for it != nil && it.Next() { //大负数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			it = kv.Floor(U1(prestr + s(sfz(vmax))))
			for it != nil && it.Prev() { //大正数到小
				keyf := zf(it.Key()[len(prestr):])
				if vmin != "" && keyf < sf(vmin) {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			for i := 0; i < len(keys)/2; i += 1 {
				if len(keys)%2 == 0 {
					keys[i], keys[len(keys)/2+i] = keys[len(keys)/2+i], keys[i]
					vals[i], vals[len(vals)/2+i] = vals[len(vals)/2+i], vals[i]
				} else {
					keys[i], keys[len(keys)/2+1+i] = keys[len(keys)/2+1+i], keys[i]
					vals[i], vals[len(vals)/2+1+i] = vals[len(vals)/2+1+i], vals[i]
				}
			}
		}
	} else if vmin != "" {
		if sf(vmin) < 0 {
			it := kv.Floor(U1(prestr + s(sfz(vmin))))
			for it.Prev() { //小的负数到大的
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf > 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
			it = kv.Ceiling(nil)
			for it != nil && it.Next() { //小的正数到大的
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf < 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
		} else {
			it := kv.Floor(U1(prestr + s(sfz(vmin))))
			for it.Next() { //小正数到大
				keyf := zf(it.Key()[len(prestr):])
				if vmax != "" && keyf > sf(vmax) || keyf < 0 {
					break
				}
				//al
				keys = append(keys, it.Key())
				vals = append(vals, it.Val())
			}
		}
	}
	return
}

func af4(a any) float32 {
	switch v := a.(type) {
	case int8:
		return f4(a.(int8))
	case int16:
		return f4(a.(int16))
	case int32:
		return f4(a.(int32))
	case int64:
		return f4(a.(int64))
	case uint8:
		return f4(a.(uint8))
	case uint16:
		return f4(a.(uint16))
	case uint32:
		return f4(a.(uint32))
	case uint64:
		return f4(a.(uint64))
	case int:
		return f4(a.(int))
	case uint:
		return f4(a.(uint))
	case float32:
		return f4(a.(float32))
	case float64:
		return f4(a.(float64))
	case bool:
		if v {
			return 1
		}
		return 0
	case string:
		return sf4(a.(string))
	case []byte:
		return zf4(v)
	default:
		dpr("type error", tn(a), a)
	}
	return 0
}

func af(a any) float64 {
	switch v := a.(type) {
	case int8:
		return f8(a.(int8))
	case int16:
		return f8(a.(int16))
	case int32:
		return f8(a.(int32))
	case int64:
		return f8(a.(int64))
	case uint8:
		return f8(a.(uint8))
	case uint16:
		return f8(a.(uint16))
	case uint32:
		return f8(a.(uint32))
	case uint64:
		return f8(a.(uint64))
	case int:
		return f8(a.(int))
	case uint:
		return f8(a.(uint))
	case float32:
		return f8(a.(float32))
	case float64:
		return f8(a.(float64))
	case bool:
		if v {
			return 1
		}
		return 0
	case string:
		return sf(a.(string))
	case []byte:
		return zf(v)
	default:
		dpr("type error", tn(a), a)
	}
	return 0
}

func numf4(a any) (float32, error) {
	switch v := a.(type) {
	case int8:
		return float32(v), nil
	case int16:
		return float32(v), nil
	case int32:
		return float32(v), nil
	case int64:
		return float32(v), nil
	case uint8:
		return float32(v), nil
	case uint16:
		return float32(v), nil
	case uint32:
		return float32(v), nil
	case uint64:
		return float32(v), nil
	case int:
		return float32(v), nil
	case uint:
		return float32(v), nil
	case float32:
		return float32(v), nil
	case float64:
		return float32(v), nil
	default:
		dpr("type error", tn(a), a)
	}
	return 0, e("undefined error", tn(a), a)
}
func numf(a any) (float64, error) {
	switch v := a.(type) {
	case int8:
		return float64(v), nil
	case int16:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint8:
		return float64(v), nil
	case uint16:
		return float64(v), nil
	case uint32:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	case int:
		return float64(v), nil
	case uint:
		return float64(v), nil
	case float32:
		return float64(v), nil
	case float64:
		return float64(v), nil
	default:
		dpr("type error", tn(a), a)
	}
	return 0, e("undefined error", tn(a), a)
}

func numI(a any) (int, error) {
	switch v := a.(type) {
	case int8:
		return int(v), nil
	case int16:
		return int(v), nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case uint8:
		return int(v), nil
	case uint16:
		return int(v), nil
	case uint32:
		return int(v), nil
	case uint64:
		return int(v), nil
	case int:
		return int(v), nil
	case uint:
		return int(v), nil
	case float32:
		return int(v), nil
	case float64:
		return int(v), nil
	default:
		dpr("type error", tn(a), a)
	}
	return 0, e("undefined error", tn(a), a)
}

func zscmp(v1, v2 any) int {
	switch v1.(type) {
	case s:
		switch v2.(type) {
		case s:
			return strings.Compare(v1.(s), v2.(s))
		case U1:
			return strings.Compare(v1.(s), s(v2.(U1)))
		default:
			E("type error", tn(v2))
		}
	case U1:
		switch v2.(type) {
		case s:
			return bytes.Compare(v1.(U1), U1(v2.(s)))
		case U1:
			return bytes.Compare(v1.(U1), v2.(U1))
		default:
			E("type error", tn(v2))
		}
	default:
		E("type error", tn(v1))
	}
	return 0
}

func scmp(v1, v2 s) int {
	return strings.Compare(v1, v2)
}

func zcmp(v1, v2 U1) int {
	return bytes.Compare(v1, v2)
}

// human size
func sihu(siz any) string {
	var size = af(siz)
	if size < 1024 {
		return fars(f8(u8(size)), 3, 2) + "BS"
	} else if size < 1024*1024 {
		return fars(float64(size)/1024, 3, 2) + "KB"
	} else if size < 1024*1024*1024 {
		return fars(float64(size)/(1024*1024), 3, 2) + "MB"
	} else if size < 1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024), 3, 2) + "GB"
	} else if size < 1024*1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024*1024), 3, 2) + "TB"
	} else if size < 1024*1024*1024*1024*1024*1024 {
		return fars(float64(size)/(1024*1024*1024*1024*1024), 3, 2) + "PB"
	} else {
		return fars(float64(size)/(1024*1024*1024*1024*1024*1024), 3, 2) + "EB"
	}
}

// regex new;
func rnew(regexstr s) *regexp.Regexp {
	return regexp.MustCompile(regexstr)
}

// regex split to strings
func rss(regexstr s, source any) []s {
	re, e := regexp.Compile(regexstr)
	if e == nil {
		switch srcv := source.(type) {
		case s:
			return re.Split(srcv, -1)
		case U1:
			return re.Split(s(srcv), -1)
		default:
			E("type error", tn(source), source)
		}
	}
	return nil
}

// regex split to bytes
func rsz(regexstr s, source any) (out [][]byte) {
	re, e := regexp.Compile(regexstr)
	if e == nil {
		switch srcv := source.(type) {
		case s:
			val := []byte(srcv)
			mas := re.FindAllSubmatchIndex(val, -1)
			beg := 0
			for _, ma := range mas {
				if ma[0]-beg >= 0 {
					out = append(out, val[beg:ma[0]])
					beg = ma[1]
				}
			}
			if beg <= len(val) {
				out = append(out, val[beg:len(val)])
			}
			return out
		case U1:
			val := srcv
			mas := re.FindAllSubmatchIndex(val, -1)
			beg := 0
			for _, ma := range mas {
				if ma[0]-beg >= 0 {
					out = append(out, val[beg:ma[0]])
					beg = ma[1]
				}
			}
			if beg <= len(val) {
				out = append(out, val[beg:len(val)])
			}
			return out
		default:
			E("type error", tn(source), source)
		}
	}
	return nil
}

// regex string to regexp.Regex
func rsr(regexstr s) (out *regexp.Regexp) {
	re, e := regexp.Compile(regexstr)
	if e == nil {
		return re
	}
	return nil
}

// regex match
func rma(regexstr s, source any) (out bool) {
	re, e := regexp.Compile(regexstr)
	if e == nil {
		switch v := source.(type) {
		case string:
			return re.MatchString(v)
		case []byte:
			return re.Match(v)
		}
	}
	return false
}

// regex replace all
func rra(regexstr s, source any, with s) s {
	switch srcv := source.(type) {
	case []byte:
		return s(regexp.MustCompile(regexstr).ReplaceAll(srcv, U1(with)))
	case string:
		return regexp.MustCompile(regexstr).ReplaceAllString(srcv, with)
	default:
		E(tn(source), source)
	}
	return ""
}

// regex replace express;$n引用匹配;
func rre(regexstr string, source any, with string, n int) string {
	re := regexp.MustCompile(regexstr)
	src := []byte{}
	switch srcv := source.(type) {
	case []byte:
		src = srcv
	case string:
		src = []byte(srcv)
	default:
		E("type error:", tn(source), source)
	}
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(with); ri += 1 {
		if ri+3 < len(with) && with[ri] == '\\' && with[ri+1] == 'x' && (with[ri+2] >= '0' && with[ri+2] <= '9' || with[ri+2] >= 'a' && with[ri+2] <= 'f' || with[ri+2] >= 'A' && with[ri+2] <= 'F') && (with[ri+3] >= '0' && with[ri+3] <= '9' || with[ri+3] >= 'a' && with[ri+3] <= 'f' || with[ri+3] >= 'A' && with[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(with[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(with) && with[ri] == '\\' && (with[ri+1] >= '0' && with[ri+1] <= '9' || with[ri+1] == '\\' || with[ri+1] == '#' || with[ri+1] == '%' || with[ri+1] == 'n' || with[ri+1] == 'r' || with[ri+1] == 't') {
			if with[ri+1] >= '0' && with[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, with[ri+1:ri+2])
				ri += 1
			} else if with[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if with[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if with[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if with[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if with[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if with[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}
		} else if ri+2 < len(with) && with[ri] == '#' && with[ri+1] >= '0' && with[ri+1] <= '9' && with[ri+2] >= '0' && with[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := with[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(with) && with[ri] == '#' && with[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := with[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, with[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	maes := re.FindAllSubmatchIndex(src, -1)
	var newpath []byte
	tagcnt := 0
	pre := 0
	nn := 0
	for _, ma := range maes {
		newpath = append(newpath, src[pre:ma[0]]...)
		gma := ma
		for _, rl := range rls {
			if len(rl) == 3 && (rl[0] == '$' || rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := src[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else if len(rl) == 2 && (rl[0] == '$' || rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := src[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else {
				newpath = append(newpath, []byte(rl)...)
			}
		}
		pre = ma[1]
		nn += 1
		if n > 0 && nn >= n {
			break
		}
	}
	newpath = append(newpath, src[pre:]...)
	if tagcnt > 0 && s(newpath) == with {
		return s(src)
	}
	if len(newpath) == 0 {
		return s(src)
	} else {
		return s(newpath)
	}
}

// month to int;
func monI(s0 s) int {
	switch s0 {
	case "Jan", "January":
		return 1
	case "Feb", "February":
		return 2
	case "Mar", "March":
		return 3
	case "Apr", "April":
		return 4
	case "May":
		return 5
	case "Jun", "June":
		return 6
	case "Jul", "July":
		return 7
	case "Aug", "August":
		return 8
	case "Sep", "September":
		return 9
	case "Oct", "October":
		return 10
	case "Nov", "November":
		return 11
	case "Dec", "December":
		return 12
	default:
		E("month word error", s0)
	}
	return -1
}

// int value occupy bits;
func Ibin(size I) I {
	if size == 0 {
		return 0
	}
	return I(math.Ceil(math.Log2(float64(size))))
}

// uint value occupy bits;
func Ubin(size U) U {
	if size == 0 {
		return 0
	}
	return U(math.Ceil(math.Log2(float64(size))))
}

// int64 value occupy bits;
func dbin(size i8) i8 {
	if size == 0 {
		return 0
	}
	return i8(math.Ceil(math.Log2(float64(size))))
}

// uint64 value occupy bits;
func ubin(size u8) u8 {
	if size == 0 {
		return 0
	}
	return u8(math.Ceil(math.Log2(float64(size))))
}

// 数值最大bit位数
func nbin[T Number](size T) T {
	if size == 0 {
		return 0
	}
	return T(math.Ceil(math.Log2(float64(size))))
}

// int value occupy bits;
func Istep(size, maxstep int) int {
	return int(ustep(u8(size), u8(maxstep)))
}

// uint value occupy bits;
func Ustep(size, maxstep uint) uint {
	return uint(ustep(u8(size), u8(maxstep)))
}

// int64 value occupy bits;
func dstep(size, maxstep int64) int64 {
	return int64(ustep(u8(size), u8(maxstep)))
}

// number ste0 value by template;
func numstep[T Number](size, maxstep T) T {
	return T(ustep(u8(size), u8(maxstep)))
}

// value numstep ceilling value;maxstep best 4096;
func ustep(size, maxstep uint64) uint64 {
	/*
	   256kb-512	1024 2048 4096 8192 16384 32768 65536 131076   256KB 512KB   1MB      2MB
	   512-8			2         4        8       16      32       64       128      256        512         1024      2048   4096
	                        512  512    512   512    512     512     512      512        512    8开始到512 3500个   8开始到4KB 5000个
	*/
	if maxstep == 0 || maxstep > 4096 {
		maxstep = 4096
	}
	sizbitcnt := ubin(size)
	switch sizbitcnt {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		if size%8 == 0 {
			return size
		} else {
			return size + 8 - size%8
		}
	case 14:
		if size%16 == 0 {
			return size
		} else {
			return size + 16 - size%16
		}
	case 15:
		if size%32 == 0 {
			return size
		} else {
			return size + 32 - size%32
		}
	case 16:
		if size%64 == 0 {
			return size
		} else {
			return size + 64 - size%64
		}
	case 17:
		if size%128 == 0 {
			return size
		} else {
			return size + 128 - size%128
		}
	case 18:
		if size%256 == 0 {
			return size
		} else {
			return size + 256 - size%256
		}
	case 19:
		if size%512 == 0 {
			return size
		} else {
			return size + 512 - size%512
		}
	case 20:
		if maxstep < 1024 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%1024 == 0 {
				return size
			} else {
				return size + 1024 - size%1024
			}
		}
	case 21:
		if maxstep < 2048 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%2048 == 0 {
				return size
			} else {
				return size + 2048 - size%2048
			}
		}
	case 22:
		if maxstep < 4096 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%4096 == 0 {
				return size
			} else {
				return size + 4096 - size%4096
			}
		}
	case 23:
		if maxstep < 8192 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%8192 == 0 {
				return size
			} else {
				return size + 8192 - size%8192
			}
		}
	case 24:
		if maxstep < 16384 {
			if size%maxstep == 0 {
				return size
			} else {
				return size + maxstep - size%maxstep
			}
		} else {
			if size%16384 == 0 {
				return size
			} else {
				return size + 16384 - size%16384
			}
		}
	default:
		if size%maxstep == 0 {
			return size
		} else {
			return size + maxstep - size%maxstep
		}
	}
}

func zfill(b []byte, c byte) []byte {
	for i := 0; i < len(b); i += 1 {
		b[i] = c
	}
	return b
}

// bytes to zero from bitpos;
func zzero(b []byte, bitpos int64) []byte {
	b[bitpos/8] &= ^uint8(0) << (8 - bitpos%8)
	for i := bitpos/8 + 1; i < led(b); i += 1 {
		b[i] = 0
	}
	return b
}

// len int64
func led(a any) int64 {
	return i8(reflect.ValueOf(a).Len())
}

// len float64
func lef(a any) float64 {
	return f8(reflect.ValueOf(a).Len())
}

// len float32
func lef4(a any) float32 {
	return f4(reflect.ValueOf(a).Len())
}

// len int32
func led4(a any) int32 {
	return i4(reflect.ValueOf(a).Len())
}

// len int16
func led2(a any) int16 {
	return i2(reflect.ValueOf(a).Len())
}

// len uint64
func leu(a any) uint64 {
	return u8(reflect.ValueOf(a).Len())
}

// len uint32
func leu4(a any) uint32 {
	return u4(reflect.ValueOf(a).Len())
}

// len uint16
func leu2(a any) uint16 {
	return u2(reflect.ValueOf(a).Len())
}

func leI(b any) int {
	return I(reflect.ValueOf(b).Len())
}

func leU(b any) uint {
	return U(reflect.ValueOf(b).Len())
}

func Ibytes() int {
	var v I
	return reflect.TypeOf(v).Bits() / 8
}

func Ubytes() int {
	var v U
	return reflect.TypeOf(v).Bits() / 8
}

// integer divide ceiling;
func idc(dv, bv int) int {
	if dv%bv == 0 {
		return dv / bv
	} else {
		return dv/bv + 1
	}
}

// integer divisor ceiling;
func IDivisorCeil(dv, bv int) int {
	if dv%bv == 0 {
		return dv
	} else {
		return (dv/bv + 1) * bv
	}
}

// integer divisor ceiling;
func UDivisorCeil(dv, bv uint) uint {
	if dv%bv == 0 {
		return dv
	} else {
		return (dv/bv + 1) * bv
	}
}

// integer divisor ceiling;
func dDivisorCeil(dv, bv int64) int64 {
	if dv%bv == 0 {
		return dv
	} else {
		return (dv/bv + 1) * bv
	}
}

// integer divisor ceiling;
func uDivisorCeil(dv, bv uint64) uint64 {
	if dv%bv == 0 {
		return dv
	} else {
		return (dv/bv + 1) * bv
	}
}

// integer divide ceiling;
func IDivCeil(dv, bv int) int {
	if dv%bv == 0 {
		return dv / bv
	} else {
		return dv/bv + 1
	}
}

// integer divide ceiling;
func UDivCeil(dv, bv uint) uint {
	if dv%bv == 0 {
		return dv / bv
	} else {
		return dv/bv + 1
	}
}

// integer divide ceiling;
func dDivCeil(dv, bv int64) int64 {
	if dv%bv == 0 {
		return dv / bv
	} else {
		return dv/bv + 1
	}
}

// integer divide ceiling;
func uDivCeil(dv, bv uint64) uint64 {
	if dv%bv == 0 {
		return dv / bv
	} else {
		return dv/bv + 1
	}
}

// integer divide ceiling;
func udc(dv, bv uint64) uint64 {
	if dv%bv == 0 {
		return dv / bv
	} else {
		return dv/bv + 1
	}
}

// is integer;
func isI(b any) bool {
	switch v := b.(type) {
	case uint8, uint16, uint32, uint64, uint, int8, int16, int32, int64, int:
		return true
	case float32:
		if v <= float32(Imax) && v >= float32(Imin) {
			return true
		}
		return false
	case float64:
		if v <= float64(Imax) && v >= float64(Imin) {
			return true
		}
		return false
	case s:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			return true
		}
		return false
	case U1:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			return true
		}
		return false
	default:
		return false
	}
	return false
}

// is in int range=rg;
func isinrgI(b any, beg, ed int) bool {
	switch v := b.(type) {
	case uint8:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint16:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint32:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint64:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case uint:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int8:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int16:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int32:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int64:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case int:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case float32:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case float64:
		if I(v) >= beg && I(v) <= ed {
			return true
		}
	case bool:
		if v {
			if 1 >= beg && 1 <= ed {
				return true
			}
		} else {
			if 0 >= beg && 0 <= ed {
				return true
			}
		}
	case s:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			va := sI(v)
			if I(va) >= beg && I(va) <= ed {
				return true
			}
			return false
		}
		return false
	case U1:
		if len(v) == 0 {
			return false
		}
		i := 0
		if v[i] == '-' && isd(v[i+1]) {
			i += 1
		}
		if isd(v[i+1]) {
			for ; i < len(v); i += 1 {
				if isd(v[i]) == false {
					return false
				}
			}
			va := sI(s(v))
			if I(va) >= beg && I(va) <= ed {
				return true
			}
			return false
		}
		return false
	default:
		return false
	}
	return false
}

// is unsigned integer;
func isuni(b any) bool {
	switch v := b.(type) {
	case uint8, uint16, uint32, uint64, uint:
		return true
	case int8:
		if v > 0 {
			return true
		}
	case int16:
		if v > 0 {
			return true
		}
	case int32:
		if v > 0 {
			return true
		}
	case int64:
		if v > 0 {
			return true
		}
	case int:
		if v > 0 {
			return true
		}
	case s:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		return true
	case U1:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		return true
	default:
		return false
	}
	return false
}

// is in range=rg;
func isinrgU(b any, beg, ed uint) bool {
	switch v := b.(type) {
	case uint8:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint16:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint32:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint64:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case uint:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int8:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int16:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int32:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int64:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case int:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case float32:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case float64:
		if U(v) >= beg && U(v) <= ed {
			return true
		}
	case bool:
		if v {
			if 1 >= beg && 1 <= ed {
				return true
			}
		} else {
			if 0 >= beg && 0 <= ed {
				return true
			}
		}
	case s:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		va := sU(v)
		if U(va) >= beg && U(va) <= ed {
			return true
		}
		return false
	case U1:
		if len(v) == 0 {
			return false
		}
		for i := 0; i < len(v); i += 1 {
			if isd(v[i]) == false {
				return false
			}
		}
		va := sU(s(v))
		if U(va) >= beg && U(va) <= ed {
			return true
		}
		return false
	default:
		return false
	}
	return false
}

// is number 2343.324324 32434.23434**324324 2343.23434*10**2344324;
func isnum(b any) bool {
	switch v := b.(type) {
	case int8, uint8, int16, uint16, int32, uint32, int64, uint64, int, uint, float64, float32:
		return true
	case s:
		n := 0
		for _, b := range v {
			if b >= '0' && b <= '9' {
				n += 1
			}
		}
		if n > 0 {
			return true
		}
	case U1:
		switch len(v) {
		case 1:
			return true
		case 2:
			return true
		case 4:
			return true
		case 8:
			return true
		}
		return false
	default:
		E("未知数据类型", tn(v))
	}
	return false
}

// is in range;
func isinrgf(b any, beg, ed float64) bool {
	switch v := b.(type) {
	case int8:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint8:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int16:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint16:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int32:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint32:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int64:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint64:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case int:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case uint:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case float64:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case float32:
		if float64(v) >= beg && float64(v) <= ed {
			return true
		}
	case s:
		va, _, bok := parseNum(U1(v), 0)
		if float64(va) >= beg && float64(va) <= ed {
			return true
		}
		return bok
	case U1:
		va, _, bok := parseNum(U1(v), 0)
		if float64(va) >= beg && float64(va) <= ed {
			return true
		}
		return bok
	default:
		E("未知数据类型", tn(v))
	}
	return false
}

func isMonthDay(in any, year, month int) bool {
	monthdaymax := -1
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		monthdaymax = 31
	case 4, 6, 9, 11:
		monthdaymax = 30
	case 2:
		if year > 0 {
			if year%4 == 0 && year%100 != 0 {
				monthdaymax = 29
			} else if year%400 == 0 {
				monthdaymax = 29
			} else {
				monthdaymax = 28
			}
		}
	}
	switch v := in.(type) {
	case int8:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint8:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int16:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint16:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int32:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint32:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int64:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint64:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case int:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case uint:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case float64:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case float32:
		if int(v) >= 1 && int(v) <= 31 {
			if monthdaymax != -1 {
				if int(v) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case s:
		va, _, bok := parseNum(U1(v), 0)
		if bok && int(va) >= 1 && int(va) <= 31 {
			if monthdaymax != -1 {
				if int(va) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	case U1:
		va, _, bok := parseNum(U1(v), 0)
		if bok && int(va) >= 1 && int(va) <= 31 {
			if monthdaymax != -1 {
				if int(va) <= monthdaymax {
					return true
				}
			} else {
				return true
			}
		}
	default:
		E("未知数据类型", tn(v))
	}
	return false
}

// uint8 to sting;
func uusz(v any) []byte {
	return U1(uus(v))
}

// uint64 to string;
func uus(v any) string {
	return strconv.FormatUint(nuuu(v), 10)
}

// byte left set value;
func uuls(ob byte, leftcnt int, val byte) byte {
	return ((ob << leftcnt) >> leftcnt) | (val << (8 - leftcnt))
}

// byte left get value;
func uulg(ob byte, leftcnt int) byte {
	return ob >> (8 - leftcnt)
}

// byte right set value;
func uurs(ob byte, rightcnt int, val byte) byte {
	return ((ob >> rightcnt) << rightcnt) | val
}

// byte right get value;
func uurg(ob byte, rightcnt int) byte {
	return ob << (8 - rightcnt) >> (8 - rightcnt)
}

// byte middle set value left start;
func uums(oldbyte byte, start, end int, val byte) byte {
	//val=val<<(8-(end-start))>>(8-(end-start))//清楚多余位;
	return (oldbyte &^ (((1 << (end - start)) - 1) << (8 - end))) | (val << (8 - end))
}

// byte middle get value left start;
func uumg(inbyte byte, start, end int) byte {
	return inbyte & (((1 << (end - start)) - 1) << (8 - end))
}

// byte funcs
func uuh(b byte) string {
	return fmt.Sprintf("%02x", b)
}

// byte is digits
func uuisd(b byte) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	return false
}

// byte=u1 is alpha
func uuisa(b byte) bool {
	if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is lower=lo
func uuislo(b byte) bool {
	if b >= 'a' && b <= 'z' {
		return true
	}
	return false
}

// byte is upper=up
func uuisup(b byte) bool {
	if b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is punct=pt
func uuispt(b byte) bool {
	if b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return true
	}
	return false
}

// byte is alpha digit=an
func uuisad(b byte) bool {
	if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return false
	}
	return true
}

// rune=ru is digits
func ruisd(b rune) bool {
	if b >= '0' && b <= '9' {
		return true
	}
	return false
}

// byte=u1 is alpha
func ruisa(b rune) bool {
	if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is lower=lo
func ruislo(b rune) bool {
	if b >= 'a' && b <= 'z' {
		return true
	}
	return false
}

// byte is upper=up
func ruisup(b rune) bool {
	if b >= 'A' && b <= 'Z' {
		return true
	}
	return false
}

// byte is punct=pt
func ruispt(b rune) bool {
	if b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return true
	}
	return false
}

// byte is alpha digit=an
func ruisad(b rune) bool {
	if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
		return false
	}
	return true
}

// bytes is alpha;
func zisa(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// bytes is lower
func zislo(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'a' && b <= 'z') {
			return true
		}
	}
	return false
}

// bytes is upper
func zisup(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// bytes is digits seporate by byte
func zisdsb(bs []byte, sep byte) bool {
	if len(bs) == 0 {
		return false
	}
	for bi, b := range bs {
		if !(b >= '0' && b <= '9') {
			if bi > 0 && b == sep && bi+1 < len(bs) && uuisd(bs[bi+1]) {
				i := bi + 2
				for ; i < len(bs); i += 1 {
					if !(b >= '0' && b <= '9') {
						return false
					}
				}
				if i == len(bs) {
					return true
				}
			}
			return false
		}
	}
	return true
}

// is bytes puncts
func zispt(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= ' ' && b < 127 && !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z')) {
			return false
		}
	}
	return true
}

// is bytes digits
func zisd(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// bytes is alpha number;
func zisan(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z') {
			return false
		}
	}
	return true
}

// bytes is hex;
func zish(bs []byte) bool {
	if len(bs) == 0 {
		return false
	}
	for _, b := range bs {
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F') {
			return false
		}
	}
	return true
}

// any to int;
func aI(a any) int {
	var s string
	switch v := a.(type) {
	case int:
		return I(v)
	case int8:
		return I(v)
	case int16:
		return I(v)
	case int32:
		return I(v)
	case int64:
		return I(v)
	case uint:
		return I(v)
	case uint8:
		return I(v)
	case uint16:
		return I(v)
	case uint32:
		return I(v)
	case uint64:
		return I(v)
	case float32:
		return I(v)
	case float64:
		return I(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zI(v)
	case string:
		s = string(a.(string))
	default:
		E("unsupport type", tn(a))
	}
	i := 0
	if s[i] == '-' || s[i] == '+' {
		i += 1
		if i < len(s) && !(s[i+1] >= '0' && s[i+1] <= '9') {
			return 0
		}
	}
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
				}
			}
			if s[i] == 'e' || s[i] == 'E' {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s); i++ {
						if !(s[i] >= '0' && s[i] <= '9') {
							break
						}
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	if strings.Index(s[:i], "e") == -1 && strings.Index(s[:i], "E") == -1 {
		i64, i64e := strconv.ParseInt(s[:i], 10, 64)
		if i64e == nil {
			return int(i64)
		}
	} else {
		f64, f64e := strconv.ParseFloat(s[:i], 64)
		if f64e == nil {
			return int(f64)
		}
	}
	return 0
}

// any to uint;
func aU(a any) uint {
	switch v := a.(type) {
	case int:
		return U(v)
	case int8:
		return U(v)
	case int16:
		return U(v)
	case int32:
		return U(v)
	case int64:
		return U(v)
	case uint:
		return U(v)
	case uint8:
		return U(v)
	case uint16:
		return U(v)
	case uint32:
		return U(v)
	case uint64:
		return U(v)
	case float32:
		return U(v)
	case float64:
		return U(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zU(v)
	case string:
		return sU(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint64;
func au(a any) uint64 {
	switch v := a.(type) {
	case int:
		return u8(v)
	case int8:
		return u8(v)
	case int16:
		return u8(v)
	case int32:
		return u8(v)
	case int64:
		return u8(v)
	case uint:
		return u8(v)
	case uint8:
		return u8(v)
	case uint16:
		return u8(v)
	case uint32:
		return u8(v)
	case uint64:
		return u8(v)
	case float32:
		return u8(v)
	case float64:
		return u8(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zu(v)
	case string:
		return su(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int64;
func ad(a any) int64 {
	switch v := a.(type) {
	case int:
		return i8(v)
	case int8:
		return i8(v)
	case int16:
		return i8(v)
	case int32:
		return i8(v)
	case int64:
		return i8(v)
	case uint:
		return i8(v)
	case uint8:
		return i8(v)
	case uint16:
		return i8(v)
	case uint32:
		return i8(v)
	case uint64:
		return i8(v)
	case float32:
		return i8(v)
	case float64:
		return i8(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zd(v)
	case string:
		return sd(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint32;
func au4(a any) uint32 {
	switch v := a.(type) {
	case int:
		return u4(v)
	case int8:
		return u4(v)
	case int16:
		return u4(v)
	case int32:
		return u4(v)
	case int64:
		return u4(v)
	case uint:
		return u4(v)
	case uint8:
		return u4(v)
	case uint16:
		return u4(v)
	case uint32:
		return u4(v)
	case uint64:
		return u4(v)
	case float32:
		return u4(v)
	case float64:
		return u4(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zu4(v)
	case string:
		return su4(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int32;
func ad4(a any) int32 {
	switch v := a.(type) {
	case int:
		return i4(v)
	case int8:
		return i4(v)
	case int16:
		return i4(v)
	case int32:
		return i4(v)
	case int64:
		return i4(v)
	case uint:
		return i4(v)
	case uint8:
		return i4(v)
	case uint16:
		return i4(v)
	case uint32:
		return i4(v)
	case uint64:
		return i4(v)
	case float32:
		return i4(v)
	case float64:
		return i4(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zd4(v)
	case string:
		return sd4(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint16;
func au2(a any) uint16 {
	switch v := a.(type) {
	case int:
		return u2(v)
	case int8:
		return u2(v)
	case int16:
		return u2(v)
	case int32:
		return u2(v)
	case int64:
		return u2(v)
	case uint:
		return u2(v)
	case uint8:
		return u2(v)
	case uint16:
		return u2(v)
	case uint32:
		return u2(v)
	case uint64:
		return u2(v)
	case float32:
		return u2(v)
	case float64:
		return u2(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zu2(v)
	case string:
		return su2(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int32;
func ad2(a any) int16 {
	switch v := a.(type) {
	case int:
		return i2(v)
	case int8:
		return i2(v)
	case int16:
		return i2(v)
	case int32:
		return i2(v)
	case int64:
		return i2(v)
	case uint:
		return i2(v)
	case uint8:
		return i2(v)
	case uint16:
		return i2(v)
	case uint32:
		return i2(v)
	case uint64:
		return i2(v)
	case float32:
		return i2(v)
	case float64:
		return i2(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zd2(v)
	case string:
		return sd2(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to uint8;
func auu(a any) uint8 {
	switch v := a.(type) {
	case int:
		return u1(v)
	case int8:
		return u1(v)
	case int16:
		return u1(v)
	case int32:
		return u1(v)
	case int64:
		return u1(v)
	case uint:
		return u1(v)
	case uint8:
		return u1(v)
	case uint16:
		return u1(v)
	case uint32:
		return u1(v)
	case uint64:
		return u1(v)
	case float32:
		return u1(v)
	case float64:
		return u1(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zuu(v)
	case string:
		return suu(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

// any to int8;
func add(a any) int8 {
	switch v := a.(type) {
	case int:
		return i1(v)
	case int8:
		return i1(v)
	case int16:
		return i1(v)
	case int32:
		return i1(v)
	case int64:
		return i1(v)
	case uint:
		return i1(v)
	case uint8:
		return i1(v)
	case uint16:
		return i1(v)
	case uint32:
		return i1(v)
	case uint64:
		return i1(v)
	case float32:
		return i1(v)
	case float64:
		return i1(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case []byte:
		return zdd(v)
	case string:
		return sdd(v)
	default:
		E("type error", tn(v), v)
	}
	return 0
}

func zf(k U1) float64 {
	switch len(k) {
	case 1:
		return f8(k[0])
	case 2:
		return f8(binary.BigEndian.Uint16(k[:2]))
	case 4:
		return f8(math.Float32frombits(binary.BigEndian.Uint32(k[:4])))
	case 8:
		return math.Float64frombits(binary.BigEndian.Uint64(k[:8]))
	default:
		E("unsupport bytes to float64", k)
	}
	return 00
}

func zf4(k U1) float32 {
	return f4(zf(k))
}

func fz(f8 float64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 8))
	}
	fu := math.Float64bits(f8)
	binary.BigEndian.PutUint64(buf[0][:8], fu)
	return buf[0][:8]
}

func f4z(f8 float32, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 4))
	}
	fu := math.Float32bits(f8)
	binary.BigEndian.PutUint32(buf[0][:4], fu)
	return buf[0][:4]
}

// bytes little endian uint64
func zleu(k U1) uint64 {
	return binary.LittleEndian.Uint64(k[:8])
}

// bytes big endian uint64
func zbeu(k U1) uint64 {
	return binary.BigEndian.Uint64(k[:8])
}

// bytes little endian uint32
func zleu4(k U1) uint32 {
	return binary.LittleEndian.Uint32(k[:4])
}

// bytes big endian uint32
func zbeu4(k U1) uint32 {
	return binary.BigEndian.Uint32(k[:4])
}

// bytes little endian uint16
func zleu2(k U1) uint16 {
	return binary.LittleEndian.Uint16(k[:2])
}

// bytes big endian uint16
func zbeu2(k U1) uint16 {
	return binary.BigEndian.Uint16(k[:2])
}

// uint64 little endian bytes
func ulez(d8 any, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 8))
	}
	binary.LittleEndian.PutUint64(buf[0][:8], au(d8))
	return buf[0][:8]
}

// uint64 big endian bytes
func ubez(d8 any, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 8))
	}
	binary.BigEndian.PutUint64(buf[0][:8], au(d8))
	return buf[0][:8]
}

// uint32 little endian bytes
func u4lez(d8 any, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 4))
	}
	binary.LittleEndian.PutUint32(buf[0][:4], au4(d8))
	return buf[0][:4]
}

// uint32 big endian bytes
func u4bez(d8 any, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 4))
	}
	binary.BigEndian.PutUint32(buf[0][:4], au4(d8))
	return buf[0][:4]
}

// uint16 little endian bytes
func u2lez(d8 any, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 2))
	}
	binary.LittleEndian.PutUint16(buf[0][:2], au2(d8))
	return buf[0][:2]
}

// uint16 big endian bytes
func u2bez(d8 any, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 2))
	}
	binary.BigEndian.PutUint16(buf[0][:2], au2(d8))
	return buf[0][:2]
}

// int64 abs
func dabs(v any) i8 {
	out := ad(v)
	if out < 0 {
		return -out
	}
	return out
}
func d4abs(v any) i4 {
	out := ad4(v)
	if out < 0 {
		return -out
	}
	return out
}
func d2abs(v any) i2 {
	out := ad2(v)
	if out < 0 {
		return -out
	}
	return out
}
func ddabs(v any) i1 {
	out := add(v)
	if out < 0 {
		return -out
	}
	return out
}

func Iabs(v any) I {
	out := aI(v)
	if out < 0 {
		return -out
	}
	return out
}
func f4abs(v f4) f4 {
	return f4(math.Abs(f8(v)))
}
func fabs(v f8) f8 {
	return math.Abs(v)
}

// bool to bytes
func boz(b bool) U1 {
	if b {
		return []byte{1}
	} else {
		return []byte{0}
	}
}

// bool to string to bytes
func bosz(b bool) U1 {
	if b {
		return U1("true")
	} else {
		return U1("false")
	}
}

// bytes big endian to uint64
func zu(k U1) uint64 {
	switch len(k) {
	case 1:
		return u8(k[0])
	case 2:
		return u8(binary.BigEndian.Uint16(k))
	case 4:
		return u8(binary.BigEndian.Uint32(k))
	case 8:
		return u8(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to uint32
func zu4(k U1) uint32 {
	switch len(k) {
	case 1:
		return u4(k[0])
	case 2:
		return u4(binary.BigEndian.Uint16(k))
	case 4:
		return u4(binary.BigEndian.Uint32(k))
	case 8:
		return u4(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to uint16
func zu2(k U1) uint16 {
	switch len(k) {
	case 1:
		return u2(k[0])
	case 2:
		return u2(binary.BigEndian.Uint16(k))
	case 4:
		return u2(binary.BigEndian.Uint32(k))
	case 8:
		return u2(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to uint8
func zuu(k U1) uint8 {
	switch len(k) {
	case 1:
		return u1(k[0])
	case 2:
		return u1(binary.BigEndian.Uint16(k))
	case 4:
		return u1(binary.BigEndian.Uint32(k))
	case 8:
		return u1(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int64
func zd(k U1) int64 {
	switch len(k) {
	case 1:
		return i8(k[0])
	case 2:
		return i8(binary.BigEndian.Uint16(k))
	case 4:
		return i8(binary.BigEndian.Uint32(k))
	case 8:
		return i8(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int32
func zd4(k U1) int32 {
	switch len(k) {
	case 1:
		return i4(k[0])
	case 2:
		return i4(binary.BigEndian.Uint16(k))
	case 4:
		return i4(binary.BigEndian.Uint32(k))
	case 8:
		return i4(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int16
func zd2(k U1) int16 {
	switch len(k) {
	case 1:
		return i2(k[0])
	case 2:
		return i2(binary.BigEndian.Uint16(k))
	case 4:
		return i2(binary.BigEndian.Uint32(k))
	case 8:
		return i2(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int8
func zdd(k U1) int8 {
	switch len(k) {
	case 1:
		return i1(k[0])
	case 2:
		return i1(binary.BigEndian.Uint16(k))
	case 4:
		return i1(binary.BigEndian.Uint32(k))
	case 8:
		return i1(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

// bytes big endian to int
func zI(k U1) int {
	switch len(k) {
	case 1:
		return I(k[0])
	case 2:
		return I(binary.BigEndian.Uint16(k))
	case 4:
		return I(binary.BigEndian.Uint32(k))
	case 8:
		return I(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

func Iz(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, unsafe.Sizeof([1]int{})))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[0][:8], u4(iv))
		return buf[0][:4]
	case 8:
		binary.BigEndian.PutUint64(buf[0][:8], u8(iv))
		return buf[0][:8]
	default:
		E("unknown int size")
	}
	return nil
}

// bytes big endian to uint
func zU(k U1) uint {
	switch len(k) {
	case 1:
		return U(k[0])
	case 2:
		return U(binary.BigEndian.Uint16(k))
	case 4:
		return U(binary.BigEndian.Uint32(k))
	case 8:
		return U(binary.BigEndian.Uint64(k))
	default:
		E("unsupport bytes to uint64", k)
	}
	return 0
}

func Uz(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, unsafe.Sizeof([1]uint{})))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		binary.BigEndian.PutUint32(buf[0][:8], u4(iv))
		return buf[0][:4]
	case 8:
		binary.BigEndian.PutUint64(buf[0][:8], u8(iv))
		return buf[0][:8]
	default:
		E("unknown int size")
	}
	return nil
}

func dz(a any, buf ...U1) U1 {
	return ubez(a, buf...)
}

func d4z(a any, buf ...U1) U1 {
	return u4bez(a, buf...)
}

func d2z(a any, buf ...U1) U1 {
	return u2bez(a, buf...)
}

func uz(a any, buf ...U1) U1 {
	return ubez(a, buf...)
}

func u4z(a any, buf ...U1) U1 {
	return u4bez(a, buf...)
}

func u2z(a any, buf ...U1) U1 {
	return u2bez(a, buf...)
}

// any to bytes;
func az(v any, buf ...U1) U1 {
	switch v.(type) {
	case bool:
		if v.(bool) {
			return U1("true")
		}
		return U1("false")
	case int:
		return Iz(v.(int), buf...)
	case int8:
		return U1{byte(v.(int8))}
	case int16:
		return d2z(v.(int16), buf...)
	case int32:
		return d4z(v.(int32), buf...)
	case int64:
		return dz(v.(int64), buf...)
	case uint:
		return Uz(v.(uint), buf...)
	case uint8:
		return U1{byte(v.(uint8))}
	case uint16:
		return u2z(v.(uint16), buf...)
	case uint32:
		return u4z(v.(uint32), buf...)
	case uint64:
		return uz(v.(uint64), buf...)
	case float32:
		return f4z(v.(float32), buf...)
	case float64:
		return fz(v.(float64), buf...)
	case string:
		return U1(v.(s))
	case U1:
		return U1(v.(U1))
	default:
		var bf *bytes.Buffer
		if len(buf) > 0 {
			bf = bytes.NewBuffer(buf[0][:cap(buf[0])])
		} else {
			bf = bytes.NewBuffer(nil)
		}
		je := gob.NewEncoder(bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic("unknown type " + reflect.TypeOf(v).String())
		}
	}
	return nil
}
func asz(v any) (z0 U1) {
	return U1(as(v))
}

// any to string;
func as(v any) (s0 s) {
	switch vv := v.(type) {
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int32))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", v.(float64))
	case bool:
		if v.(bool) {
			return "true"
		}
		return "false"
	case []byte:
		out := []byte("[]byte{")
		for vi, v := range vv {
			if vi > 0 {
				out = append(out, ',')
			}
			out = append(out, U1(uus(v))...)
		}
		out = append(out, '}')
		return s(out)
	case string:
		return v.(string)
	case error:
		return vv.Error()
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("%p%#v", v, v)
	}
	return ""
}

// U1 to any template
func zat[T any](b []byte) (ov T) {
	var v T
	switch any(v).(type) {
	case int:
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case uint:
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case int8:
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case uint8:
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case int16:
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case uint16:
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case int32:
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case uint32:
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case int64:
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case uint64:
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case float32:
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return ov
		}
	case float64:
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return ov
		}
	case string:
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case []uint8:
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func z2I(k U1) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 16))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz2(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 2))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 16, u8(iv))
		return buf[0][:2]
	default:
		E("unknown int size")
	}
	return nil

}

func z3I(k U1) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 24))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz3(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 3))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 24, u8(iv))
		return buf[0][:3]
	default:
		E("unknown int size")
	}
	return nil

}

func z4I(k U1) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 32))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz4(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 4))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 32, u8(iv))
		return buf[0][:4]
	default:
		E("unknown int size")
	}
	return nil
}

func z5I(k U1) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 40))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz5(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 5))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 40, u8(iv))
		return buf[0][:5]
	default:
		E("unknown int size")
	}
	return nil

}

func z6I(k U1) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 48))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz6(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 6))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 48, u8(iv))
		return buf[0][:6]
	default:
		E("unknown int size")
	}
	return nil

}

func z7I(k U1) int {
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 56))
	default:
		E("unknown int size")
	}
	return 0
}

func Iz7(iv int, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 7))
	}
	switch unsafe.Sizeof([1]int{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 56, u8(iv))
		return buf[0][:7]
	default:
		E("unknown int size")
	}
	return nil

}

func z2U(k U1) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 16))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz2(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 2))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 16, u8(iv))
		return buf[0][:2]
	default:
		E("unknown uint size")
	}
	return nil

}

func z3U(k U1) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 24))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz3(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 3))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 24, u8(iv))
		return buf[0][:3]
	default:
		E("unknown uint size")
	}
	return nil

}

func z4U(k U1) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 32))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz4(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 4))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 32, u8(iv))
		return buf[0][:4]
	default:
		E("unknown uint size")
	}
	return nil

}

func z5U(k U1) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 40))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz5(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 5))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 40, u8(iv))
		return buf[0][:5]
	default:
		E("unknown uint size")
	}
	return nil

}

func z6U(k U1) int {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return I(zgu(k, 0, 48))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz6(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 6))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 48, u8(iv))
		return buf[0][:6]
	default:
		E("unknown uint size")
	}
	return nil

}

func z7U(k U1) uint {
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		return U(zgu(k, 0, 56))
	default:
		E("unknown uint size")
	}
	return 0
}

func Uz7(iv uint, buf ...U1) U1 {
	if buf == nil {
		buf = append(buf, make(U1, 7))
	}
	switch unsafe.Sizeof([1]uint{}) {
	case 4:
		E("int size is 4 error")
	case 8:
		zsu(buf[0], 0, 56, u8(iv))
		return buf[0][:7]
	default:
		E("unknown uint size")
	}
	return nil
}

func z2d(k U1) int64 {
	return i8(zgu(k, 0, 16))
}

func dz2(dv int64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 2))
	}
	zsu(buf[0], 0, 16, u8(dv))
	return buf[0][:2]
}

func z3d(k U1) int64 {
	return i8(zgu(k, 0, 24))
}

func dz3(dv int64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 3))
	}
	zsu(buf[0], 0, 24, u8(dv))
	return buf[0][:3]
}

func z4d(k U1) int64 {
	return i8(zgu(k, 0, 32))
}

func dz4(dv int64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 4))
	}
	zsu(buf[0], 0, 32, u8(dv))
	return buf[0][:4]
}

func z5d(k U1) int64 {
	return i8(zgu(k, 0, 40))
}

func dz5(dv int64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 5))
	}
	zsu(buf[0], 0, 40, u8(dv))
	return buf[0][:5]
}

func z6d(k U1) int64 {
	return i8(zgu(k, 0, 48))
}

func dz6(dv int64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 6))
	}
	zsu(buf[0], 0, 48, u8(dv))
	return buf[0][:6]
}

func z7d(k U1) int64 {
	return i8(zgu(k, 0, 56))
}

func dz7(dv int64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 7))
	}
	zsu(buf[0], 0, 56, u8(dv))
	return buf[0][:7]
}

func z5u(k U1) uint64 {
	return u8(zgu(k, 0, 40))
}

func uz2(dv uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 2))
	}
	zsu(buf[0], 0, 16, u8(dv))
	return buf[0][:2]
}

func z2u(k U1) uint64 {
	return u8(zgu(k, 0, 16))
}

func uz3(dv uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 3))
	}
	zsu(buf[0], 0, 24, u8(dv))
	return buf[0][:3]
}

func z3u(k U1) uint64 {
	return u8(zgu(k, 0, 24))
}

func uz4(dv uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 4))
	}
	zsu(buf[0], 0, 32, u8(dv))
	return buf[0][:4]
}

func z4u(k U1) uint64 {
	return u8(zgu(k, 0, 32))
}

func uz5(dv uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 5))
	}
	zsu(buf[0], 0, 40, u8(dv))
	return buf[0][:5]
}

func z6u(k U1) uint64 {
	return u8(zgu(k, 0, 48))
}

func uz6(dv uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 6))
	}
	zsu(buf[0], 0, 48, u8(dv))
	return buf[0][:6]
}

func z7u(k U1) uint64 {
	return u8(zgu(k, 0, 56))
}

func uz7(dv uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 7))
	}
	zsu(buf[0], 0, 56, u8(dv))
	return buf[0][:7]
}

func znu(k U1, n int) uint64 {
	return u8(zgu(k, 0, u8(n)*8))
}

func uzn(dv, n uint64, buf ...U1) U1 {
	if len(buf) == 0 {
		buf = append(buf, make(U1, n))
	}
	zsu(buf[0], 0, n*8, u8(dv))
	return buf[0][:n]
}

// n bit int in uint to int;
func udn(v, n uint64) int64 {
	if v&(1<<(n-1)) != 0 {
		return -i8((v << (64 - n + 1)) >> (64 - n + 1))
	} else {
		return i8((v << (64 - n)) >> (64 - n))
	}
}

// n bit int in uint to uint;
func dun(v i8, n uint64) uint64 {
	if v < 0 {
		return u8((v<<(64-n+1))>>(64-n+1)) | 1<<(n-1)
	} else {
		return u8((v << (64 - n + 1)) >> (64 - n + 1))
	}
}

// any to float64;
func a2f(a any) (v float64) {
	var s string
	switch a.(type) {
	case []byte:
		s = string(a.([]byte))
	case string:
		s = string(a.(string))
	default:
		E("type error", tn(a), a)
	}
	i := 0
	if s[i] == '-' || s[i] == '+' {
		i += 1
		if i < len(s) && !(s[i+1] >= '0' && s[i+1] <= '9') {
			return 0
		}
	}
	for ; i < len(s); i++ {
		if !(s[i] >= '0' && s[i] <= '9') {
			if s[i] == '.' {
				i += 1
				if i < len(s) && s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
					}
				} else {
					i -= 1
				}
			}
			if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
				i += 1
				if s[i] == '-' || s[i] == '+' {
					i += 1
				}
				if s[i] >= '0' && s[i] <= '9' {
					for ; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
					}
				} else {
					i -= 1
					if s[i] == '-' || s[i] == '+' {
						i -= 1
					}
				}
			}
			break
		}
	}
	f64, f64e := strconv.ParseFloat(s[:i], 64)
	if f64e == nil {
		return f64
	}
	return 0
}

func abs[T Number](a T) T {
	if a < 0 {
		return -a
	}
	return a
}

// uint64 lefdt set value;
func uls(ob uint64, vbn int, lb u8) uint64 {
	return ob&((1<<(64-vbn))-1) | lb<<(64-vbn)
}

// uint64 left get value;
func ulg(ob uint64, vbn int) uint64 {
	return ob >> (64 - vbn)
}

// uint64 get bits by bit pisitions
func ugv(ob uint64, pos ...int) (ret uint64) {
	n := len(pos)
	for _, p := range pos {
		ret |= 1 & (ob >> (64 - p)) << (n - 1)
		n -= 1
	}
	return ret
}

// uint64 right set value;
func urs(ob uint64, vbn int, v u8) u8 {
	return ob&(((1<<(64-vbn))-1)<<vbn) | v
}

// uint64 right get value;
func urg(ob uint64, vbn int) u8 {
	return ob << (64 - vbn) >> (64 - vbn)
}

// uint64 middle set value;
func ums(ob u8, st, vbn int, v u8) u8 {
	return ob&^(((1<<vbn)-1)<<(64-st-vbn)) | v<<(64-st-vbn)
}

// uint64 middle get value;
func umg(ob u8, st, vbn int) u8 {
	return ob & (((1 << vbn) - 1) << (64 - st - vbn))
}

// any integer middle get;
func itg[T Integer](ob T, st, vbn int) T {
	return ob & (((1 << vbn) - 1) << (64 - st - vbn))
}

type FileLineIter struct {
	fh *os.File
	bl *bufio.Reader
	li []byte
	er error
}

// file open with create append;
func NewFileLineIter(path string) (fli *FileLineIter) {
	of, ofe := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if ofe != nil {
		ppr(ofe)
	}
	bl := bufio.NewReader(of)
	return &FileLineIter{fh: of, bl: bl}
}

func (fli *FileLineIter) Next() (bo bool) {
	fli.li, fli.er = fli.bl.ReadBytes('\n')
	if fli.er != nil {
		return false
	}
	return true
}

func (fli *FileLineIter) Line() (U1, error) {
	return fli.li, fli.er
}

func (fli *FileLineIter) Close() error {
	return fli.fh.Close()
}

// path funcs
// path env find name
func paefn(name string) (fullpath s) {
	es := os.Environ()
	ss := rss("[/\\\\]+", dicur())
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]", aa)
		for _, pa := range pals {
			if pae(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return errors.New("found")
		}
		return nil
	})
	return fullpath
}

// dir size
func disize(dir string) int64 {
	totalsize := i8(0)
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		totalsize += info.Size()
		return nil
	})
	return totalsize
}

// dir parent dirs
func dips(dipath string) (pds []s) {
	es := []string{}
	ss := rss("[/\\\\]+", dipath)
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	return es
}

// dir env filter file;
func dienvflfi(dipath, name string) (fullpath s) {
	es := []string{}
	ss := rss("[/\\\\]+", dipath)
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]]", aa)
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	filepath.Walk(dipath, func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// dir env filter dir;
func dienvfldi(dipath, name string) (fullpath s) {
	es := []string{}
	ss := rss("[/\\\\]+", dipath)
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]]", aa)
		for _, pa := range pals {
			if die(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	dialldi(dipath, func(path string, islink bool, di fs.DirEntry) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env filter file;
func envflfi(name string) (fullpath s) {
	es := os.Environ()
	ss := rss("[/\\\\]+", dicur())
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]]", aa)
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env filter dir;
func envfldi(name string) (fullpath s) {
	es := os.Environ()
	ss := rss("[/\\\\]+", dicur())
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]]", aa)
		for _, pa := range pals {
			if die(pa + "/" + name) {
				return distd(pa + "/" + name)
			}
		}
	}
	dialldi(dicur(), func(path string, islink bool, di fs.DirEntry) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

func pastat(path string) fs.FileInfo {
	st, ste := os.Stat(path)
	if ste == nil {
		return st
	}
	return nil
}

func pastd(path string) string {
	return paa(path)
}

// path dir
func padi(pa s) s {
	pa = paa(pa)
	pa = strr(pa, "/\\")
	pi := slia(pa, "/\\")
	if pi == -1 {
		return ""
	}
	return pa[:pi+1]
}

// path size
func pasi(pa s) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		if st.IsDir() {
			totalsize := i8(0)
			filepath.Walk(pa, func(path string, info fs.FileInfo, err error) error {
				totalsize += info.Size()
				return nil
			})
			return totalsize
		} else {
			return st.Size()
		}
	}
	return 0
}

// path to absolute full path;
func paa(path string) string {
	if path == "" {
		return ""
	}
	var bprefixslash bool
	if path[0] == '/' || path[0] == '\\' {
		bprefixslash = true
	}
	var bsepend bool
	if path[len(path)-1] == '/' || path[len(path)-1] == '\\' {
		bsepend = true
	}
	path = regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	cdir := ""
	if runtime.GOOS == "windows" {
		if path[1] != ':' {
			cdir = dicur()
		}
	} else if path[0] != '/' {
		cdir = dicur()
	}
	cdirls := strings.Split(cdir, "/")
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if path[0] == '/' || path[1] == ':' {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	pathls := strings.Split(path, "/")
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			cdirls = append(cdirls, pathls[i])
		}
	}
	okpath := strings.Join(cdirls, "/")
	if bsepend {
		okpath += "/"
	}
	if die(okpath) {
		if !strings.HasSuffix(okpath, "/") {
			okpath += "/"
		}
	}
	return okpath
}

// path to absolute path;path can be url;referpath 如是目录必须"/"结尾;"
func paabs(path, referpath string) string {
	if path == "" {
		return ""
	}
	if si(path, "://") != -1 {
		nsi := si(path, "#")
		if nsi != -1 {
			path = path[:nsi]
		}
		return path
	}
	if path[0] == '#' {
		return referpath
	}
	if path[0] == '/' || path[1] == ':' {
		return path
	}
	var bprefixslash bool
	if path[0] == '/' || path[0] == '\\' {
		bprefixslash = true
	}
	var bsepend bool
	if path[len(path)-1] == '/' || path[len(path)-1] == '\\' {
		bsepend = true
	}
	path = regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	cdir := referpath
	cdirls := strings.Split(cdir, "/")
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if path[0] == '/' || path[1] == ':' {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	pathls := strings.Split(path, "/")
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			cdirls = append(cdirls, pathls[i])
		}
	}
	if len(cdirls) >= 3 && len(cdirls[0]) > 0 && cdirls[0][len(cdirls[0])-1] == ':' && cdirls[1] == "" && cdirls[2] == "" {
		for i := 0; i < len(cdirls); i += 1 {
			cdirls[i] = slo(cdirls[i])
			if i == 0 {
				break
			}
		}
	}
	okpath := strings.Join(cdirls, "/")
	if bsepend {
		okpath += "/"
	}
	return okpath
}

var httphostre = regexp.MustCompile("(?i)https?://[^/]+/")

func UrlStd(url string) (outurl string) {
	if sprei(url, "http://") || sprei(url, "https://") {
		hsi := si(url[8:], "/")
		if hsi == -1 {
			url = slo(url) + "/"
		} else {
			url = slo(url[:8+hsi]) + url[8+hsi:]
		}
	}
	uqi := si(url, "?")
	if uqi != -1 {
		urlpre := srex(url[:uqi], "([^:])/+", "#1/", -1)
		namevals := ssp(url[uqi+1:], "&")
		var names []string
		var vals []string
		for _, nv := range namevals {
			nvsegs := ssp(nv, "=")
			if len(nvsegs) == 2 {
				names = append(names, nvsegs[0])
				vals = append(vals, nvsegs[1])
			}
		}
		Sort[string](names, scmp, func(i, j int) {
			vals[i], vals[j] = vals[j], vals[i]
		})
		rl := []byte{}
		for nai, na := range names {
			if nai > 0 {
				rl = append(rl, '&')
			}
			rl = append(rl, []byte(na)...)
			rl = append(rl, '=')
			rl = append(rl, []byte(vals[nai])...)
		}
		if len(rl) > 0 {
			return urlpre + "?" + s(rl)
		} else {
			return urlpre
		}
	} else {
		url = srex(url, "([^:])/+", "#1/", -1)
	}
	return url
}
func UrlParamStd(url string) (outurl string) {
	uqi := si(url, "?")
	if uqi != -1 {
		namevals := ssp(url[uqi+1:], "&")
		var names []string
		var vals []string
		for _, nv := range namevals {
			nvsegs := ssp(nv, "=")
			if len(nvsegs) == 2 {
				names = append(names, nvsegs[0])
				vals = append(vals, nvsegs[1])
			}
		}
		Sort[string](names, scmp, func(i, j int) {
			vals[i], vals[j] = vals[j], vals[i]
		})
		rl := []byte{}
		for nai, na := range names {
			if nai > 0 {
				rl = append(rl, '&')
			}
			rl = append(rl, []byte(na)...)
			rl = append(rl, '=')
			rl = append(rl, []byte(vals[nai])...)
		}
		if len(rl) > 0 {
			return url[:uqi+1] + s(rl)
		} else {
			return url[:uqi]
		}
	}
	return url
}

// url path to absolute path;path can be url;referpath 如是目录必须"/"结尾;"
func UrlAbs(path, referpath string) string {
	path = strs(path)
	nsi := si(path, "#")
	if nsi != -1 {
		path = path[:nsi]
	}
	if path == "" {
		return ""
	}
	if sprei(path, "http://") {
		return UrlStd(path)
	}
	if sprei(path, "https://") {
		return UrlStd(path)
	}
	if len(path) >= 2 && path[0] == '/' && path[1] == '/' {
		ed := si(referpath, "://")
		if ed != -1 {
			return UrlStd(referpath[:ed+1] + path)
		} else {
			pl("warning url refer path format error", referpath)
			return ""
		}
	}
	if path[0] == '/' {
		if si(path, "/../") == -1 && si(path, "/./") == -1 {
			ed := si(referpath[8:], "/")
			if ed != -1 {
				return UrlStd(referpath[:8+ed] + path)
			} else {
				pl("warning url refer path format error", referpath)
				return ""
			}
		}
	}
	if len(path) >= 3 && path[0] == ':' && path[1] == '/' && path[2] == '/' {
		ed := si(referpath, "://")
		if ed != -1 {
			return UrlStd(referpath[:ed] + path)
		} else {
			pl("warning url refer path format error", referpath)
			return ""
		}
	}
	var bprefixslash bool
	if path[0] == '/' {
		bprefixslash = true
		path = path[1:]
	}
	qi3 := si(path, "?")
	var pathsegs []string
	if qi3 != -1 {
		pathsegs = regexp.MustCompile("/+").Split(path[:qi3], -1)
	} else {
		pathsegs = regexp.MustCompile("/+").Split(path, -1)
	}
	marl := regexp.MustCompile("(https?://[^/]+/)(.*)").FindAllStringSubmatch(referpath, -1)
	if len(marl) > 0 {
		qi := si(marl[0][2], "?")
		urlpath := marl[0][2]
		if qi != -1 {
			urlpath = marl[0][2][:qi]
		}
		rfsegs := regexp.MustCompile("/+").Split(urlpath, -1)
		newsegs := []string{}
		if bprefixslash == false {
			if referpath[len(referpath)-1] == '/' {
				for _, seg := range rfsegs {
					newsegs = append(newsegs, seg)
				}
			} else {
				for segi, seg := range rfsegs {
					if segi != len(rfsegs)-1 {
						newsegs = append(newsegs, seg)
					}
				}
			}
		}
		for _, seg := range pathsegs {
			switch seg {
			case ".":
			case "..":
				if len(newsegs)-1 >= 0 {
					newsegs = newsegs[:len(newsegs)-1]
				}
			default:
				newsegs = append(newsegs, seg)
			}
		}
		if len(newsegs) > 0 {
			newsegs[len(newsegs)-1] = UrlParamStd(newsegs[len(newsegs)-1])
		}
		if qi3 != -1 {
			return slo(marl[0][1]) + sjoin(newsegs, "/") + UrlParamStd(path[qi3:])
		} else {
			return slo(marl[0][1]) + sjoin(newsegs, "/")
		}
	}
	return ""
}

// path relate to current dir;
func parelcur(pa string) string {
	pa = pastd(pa)
	cdir := dicur()
	p1s := regexp.MustCompile("[/\\\\]").Split(pa, -1)
	p2s := regexp.MustCompile("[/\\\\]").Split(cdir, -1)
	i := 0
	for i = 0; i < len(p1s); i++ {
		if i < len(p2s) && p1s[i] == p2s[i] {
			continue
		} else {
			break
		}
	}
	pathnew := ""
	for j := 0; j < len(p1s)-(i+1); j++ {
		pathnew += ".." + "/"
	}
	pathnew += strings.Join(p2s[i:], "/")
	return pathnew
}

// path relate to relpath;
func parel(path, relpath string) string {
	pa := pastd(path)
	cdir := relpath
	p1s := ssa(pa, "/\\")
	p2s := ssa(cdir, "/\\")
	i := 0
	for i = 0; i < len(p1s); i++ {
		if i < len(p2s) && p1s[i] == p2s[i] {
			continue
		} else {
			break
		}
	}
	pathnew := ""
	for j := 0; j < len(p1s)-(i+1); j++ {
		pathnew += "../"
	}
	pathnew += strings.Join(p2s[i:], "/")
	return pathnew
}

// path exist;
func pae(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	} else {
		return false
	}
}

// strings funcs
// strings compare
func sscmp(s1, s2 []s) int {
	monI := min(len(s1), len(s2))
	for i := 0; i < monI; i += 1 {
		if cv := scmp(s1[i], s2[i]); cv != 0 {
			return cv
		}
	}
	if len(s1) > len(s2) {
		return 1
	} else if len(s1) < len(s2) {
		return -1
	} else {
		return 0
	}
}

// split any char in sep
func ssa(src, sep string) (out []string) {
	r := rsr("[" + srs(sep) + "]")
	return r.Split(src, -1)
}

func srr(v, regex, with string) string {
	return regexp.MustCompile(regex).ReplaceAllString(v, with)
}

func zrr(v []byte, regex string, with []byte) []byte {
	return regexp.MustCompile(regex).ReplaceAll(v, with)
}

// strings remove empty
func srms(ss []s) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if ss[i] == "" {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// strings remove value
func srmv(ss []s, val s) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if ss[i] == val {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// strings remove by regex=rx
func s1drmrx(ss []s, re *regexp.Regexp) (so []s) {
	for i := len(ss) - 1; i >= 0; i -= 1 {
		if re.MatchString(ss[i]) {
			ss = append(ss[:i], ss[i+1:]...)
		}
	}
	return ss
}

// []string funcs
func s1scp(v []string) (o []string) {
	for _, sv := range v {
		o = append(o, sv)
	}
	return o
}
func sp1scp(v *[]string) (o []string) {
	for _, sv := range *v {
		o = append(o, sv)
	}
	return o
}

// string funcs
// string is integer
func siI(v s) (b bool) {
	return numre.MatchString(v)
}

// string is float
func sisf(v s) (b bool) {
	if len(v) == 0 {
		return false
	}
	var dotcnt, ecnt uint8
	i := 0
	if v[0] == '-' {
		i += 1
	}
	if uuisd(v[i]) {
		i += 1
		for ; i < len(v); i += 1 {
			if uuisd(v[i]) {
				//do nothin
			} else if v[i] == '.' && dotcnt == 0 && ecnt == 0 && i+1 < len(v) && uuisd(v[i+1]) {
				dotcnt += 1
				i += 1
			} else if (v[i] == 'e' || v[i] == 'E') && ecnt == 0 {
				if i+1 < len(v) && uuisd(v[i+1]) {
					ecnt += 1
					i += 1
				} else if i+2 < len(v) && v[i+1] == '-' && uuisd(v[i+2]) {
					ecnt += 1
					i += 2
				} else {
					return false
				}
			} else {
				return false
			}
		}
		return true
	}
	return false
}

func sisU(v string) bool {
	if len(v) == 0 {
		return false
	}
	for _, c := range v {
		if !ruisd(c) {
			return false
		}
	}
	return true
}

func sisI(v string) bool {
	if len(v) == 0 {
		return false
	}
	i := 0
	if v[0] == '-' {
		i += 1
	}
	if i < len(v) {
		for ; i < len(v); i += 1 {
			if !uuisd(v[i]) {
				return false
			}
		}
		return true
	} else {
		return false
	}
}

func sitm(v s) (b bool) {
	if tmre.MatchString(v) {
		return true
	}
	return b
}

// string split by seporater;
func ssp(s0 any, sep s) []s {
	switch s0.(type) {
	case U1:
		return strings.Split(s(s0.(U1)), s(sep))
	case s:
		return strings.Split(s(s0.(s)), s(sep))
	default:
		E("type errror", tn(s0))
	}
	return nil
}

// string split by seporater n;
func sspn(s0 s, sep s, n int) []s {
	return strings.SplitN(s0, s(sep), n)
}

// bytes split by seporater;
func zsp(s0 U1, sep any) []U1 {
	switch sep.(type) {
	case s:
		return bytes.Split(s0, U1(sep.(s)))
	case U1:
		return bytes.Split(s0, U1(sep.(U1)))
	default:
		return bytes.Split(s0, az(sep))
	}
}

// string first split string;
func sfs(s0, sep s) s {
	i := si(s0, sep)
	if i == -1 {
		i = len(s0)
	}
	return s0[:i]
}

// string split string 0;
func ss0(s0, sep s) s {
	i := si(s0, sep)
	if i == -1 {
		i = len(s0)
	}
	return s0[:i]
}

// bytes first split bytes;
func zfs(s0, sep U1) U1 {
	i := zi(s0, sep)
	return s0[:i]
}

func ddz(v i1) U1 {
	return []byte{byte(v)}
}

func uuz(v u1) U1 {
	return []byte{byte(v)}
}

// string concate bytes;
func sco(as ...any) (o s) {
	return scos("", as...)
}

func scos(sep s, as ...any) (o s) {
	ob := []byte{}
	for ai, a := range as {
		switch a.(type) {
		case s:
			ob = append(ob, U1(a.(s))...)
		case []byte:
			ob = append(ob, U1(a.(U1))...)
		case I:
			ob = append(ob, U1(Iz(a.(I)))...)
		case U:
			ob = append(ob, U1(Uz(a.(U)))...)
		case i8:
			ob = append(ob, U1(dz(a.(i8)))...)
		case u8:
			ob = append(ob, U1(uz(a.(u8)))...)
		case i4:
			ob = append(ob, U1(d4z(a.(i4)))...)
		case u4:
			ob = append(ob, U1(u4z(a.(u4)))...)
		case i2:
			ob = append(ob, U1(d2z(a.(i2)))...)
		case u2:
			ob = append(ob, U1(u2z(a.(u2)))...)
		case i1:
			ob = append(ob, U1(ddz(a.(i1)))...)
		case u1:
			ob = append(ob, U1(uuz(a.(u1)))...)
		case f8:
			ob = append(ob, U1(fz(a.(f8)))...)
		case f4:
			ob = append(ob, U1(f4z(a.(f4)))...)
		case []s:
			for _, v := range a.([]s) {
				ob = append(ob, U1(v)...)
			}
		case [][]byte:
			for _, v := range a.([]U1) {
				ob = append(ob, U1(v)...)
			}
		case []I:
			for _, v := range a.([]I) {
				ob = append(ob, U1(Iz(v))...)
			}
		case []U:
			for _, v := range a.([]U) {
				ob = append(ob, U1(Uz(v))...)
			}
		case []i8:
			for _, v := range a.([]i8) {
				ob = append(ob, U1(dz(v))...)
			}
		case []u8:
			for _, v := range a.([]u8) {
				ob = append(ob, U1(uz(v))...)
			}
		case []i4:
			for _, v := range a.([]i4) {
				ob = append(ob, U1(d4z(v))...)
			}
		case []u4:
			for _, v := range a.([]u4) {
				ob = append(ob, U1(u4z(v))...)
			}
		case []i2:
			for _, v := range a.([]i2) {
				ob = append(ob, U1(d2z(v))...)
			}
		case []u2:
			for _, v := range a.([]u2) {
				ob = append(ob, U1(u2z(v))...)
			}
		case []i1:
			for _, v := range a.([]i1) {
				ob = append(ob, U1(ddz(v))...)
			}
		// case []u1:
		// 	ob = append(ob, U1(uuz(a.(u1)))...)
		case []f8:
			for _, v := range a.([]f8) {
				ob = append(ob, U1(fz(v))...)
			}
		case []f4:
			for _, v := range a.([]f4) {
				ob = append(ob, U1(f4z(v))...)
			}
		default:
			E("type error", tn(a), a)
		}
		if ai != len(as)-1 {
			ob = append(ob, U1(sep)...)
		}
	}
	return s(ob)
}

// string replace all string;
func sra(src any, find, with s) s {
	switch v := src.(type) {
	case s:
		return strings.Replace(v, find, with, -1)
	case U1:
		return strings.Replace(s(v), find, with, -1)
	default:
		return strings.Replace(fm("%v", src), find, with, -1)
	}
}

// string replace n times;
func srn(src any, find, with s, n int) s {
	switch v := src.(type) {
	case s:
		return strings.Replace(v, find, with, n)
	case U1:
		return strings.Replace(s(v), find, with, n)
	default:
		return strings.Replace(fm("%v", src), find, with, n)
	}
}

// string regex find=fd a string;
func sfdrx(s0, frx s) s {
	return regexp.MustCompile(frx).FindString(s0)
}

// string regex find all strings;
func sfdrxa(s0, frx s) []s {
	return regexp.MustCompile(frx).FindAllString(s0, -1)
}

// string replace=rp regex string;
func srxrpa(s0, frx, with s) string {
	return regexp.MustCompile(frx).ReplaceAllString(s0, with)
}

// trim
func tri(s0, v s) s {
	return strings.Trim(s0, v)
}

// trim right
func trr(s0, v s) s {
	return strings.TrimRight(s0, v)
}

// trim left;
func trl(s0, v s) s {
	return strings.TrimLeft(s0, v)
}

// trim space;
func trs(s0 s) s {
	return strings.Trim(s0, " \r\n\t")
}

// string index -1 return 0;
func si0(s0, sf s) I {
	pos := strings.Index(s0, sf)
	if pos == -1 {
		return 0
	}
	return pos
}

// string index -1 return max;
func sim(s0, sf s) I {
	pos := strings.Index(s0, sf)
	if pos == -1 {
		return len(s0)
	}
	return pos
}

// string prefix with;
func sprei(s0, sf s) bool {
	samecnt := 0
	for i := 0; i < len(sf); i += 1 {
		if i < len(s0) {
			if btlo(s0[i]) == btlo(sf[i]) {
				samecnt += 1
			} else {
				break
			}
		} else {
			break
		}
	}
	return samecnt == len(sf)
}

// string prefix with;
func ssufi(s0, sf s) bool {
	samecnt := 0
	st := len(s0) - len(sf)
	for i := len(sf) - 1; i >= 0; i -= 1 {
		if st+i < len(s0) {
			if btlo(s0[st+i]) == btlo(sf[i]) {
				samecnt += 1
			} else {
				break
			}
		} else {
			break
		}
	}
	return samecnt == len(sf)
}

// string has prefix
func spre(va, pre string) bool {
	return strings.HasPrefix(va, pre)
}

// string has suffix
func ssuf(va, pre string) bool {
	return strings.HasSuffix(va, pre)
}

// string prefix with;
func spres(s0 s, sfs []s) string {
	for _, sf := range sfs {
		if strings.HasPrefix(s0, sf) {
			return sf
		}
	}
	return ""
}

// string suffix with;
func ssufs(s0 s, sfs []s) string {
	for _, sf := range sfs {
		if strings.HasSuffix(s0, sf) {
			return sf
		}
	}
	return ""
}

// string prefix with;
func zpref(s0 U1, sf any) bool {
	switch v := sf.(type) {
	case []byte:
		return bytes.HasPrefix(s0, v)
	case string:
		return bytes.HasPrefix(s0, U1(v))
	default:
		E("type error", tn(v), v)
	}
	return false
}

// string suffix with;
func zsufa(s0 U1, sf any) bool {
	switch v := sf.(type) {
	case []byte:
		return bytes.HasSuffix(s0, v)
	case string:
		return bytes.HasSuffix(s0, U1(v))
	default:
		E("type error", tn(v), v)
	}
	return false
}

// string suffix with;
func zsufss(s0 U1, sfs []s) string {
	for _, sf := range sfs {
		if bytes.HasSuffix(s0, U1(sf)) {
			return sf
		}
	}
	return ""
}

// string to low;
func slo(s0 s) s {
	return strings.ToLower(s0)
}

// string to upper;
func sup(s0 s) s {
	return strings.ToUpper(s0)
}

// bytes last index any;
func zla(s0 U1, sf any) I {
	switch f8 := sf.(type) {
	case []byte:
		return bytes.LastIndexAny(s0, s(f8))
	case string:
		return bytes.LastIndexAny(s0, s(f8))
	default:
		E("bytes find value type error", tn(f8), f8)
	}
	return -1
}

// bytes find replace;
func zr(s0, sf, sr U1) U1 {
	return bytes.Replace(s0, sf, sr, -1)
}

func bnI(b bool) int {
	if b {
		return 1
	}
	return 0
}

func Ibn(i int) (b bool) {
	if i == 0 {
		return false
	}
	return true
}

// bytes is all zero
func ziszero(v U1) bool {
	for _, a := range v {
		if a != 0 {
			return false
		}
	}
	return true
}

func zbo(v U1) bool {
	switch len(v) {
	case 1:
		if v[0] != 0 {
			return true
		}
		return false
	case 2:
		if binary.BigEndian.Uint16(v) != 0 {
			return true
		}
		return false
	case 4:
		if binary.BigEndian.Uint32(v) != 0 {
			return true
		}
		return false
	case 8:
		if binary.BigEndian.Uint64(v) != 0 {
			return true
		}
		return false
	default:
		E("unsupport bytes to bool", v)
	}
	return false
}

// bool funcs
// boolean any to string;
func Bas(b any) string {
	switch b.(type) {
	case bool:
		if b.(bool) {
			return "true"
		} else {
			return "false"
		}
	case int:
		if b.(int) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int8:
		if b.(int8) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int16:
		if b.(int16) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int32:
		if b.(int32) != 0 {
			return "true"
		} else {
			return "false"
		}
	case int64:
		if b.(int64) != 0 {
			return "true"
		} else {
			return "false"
		}

	case uint:
		if b.(uint) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint8:
		if b.(uint8) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint16:
		if b.(uint16) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint32:
		if b.(uint32) != 0 {
			return "true"
		} else {
			return "false"
		}
	case uint64:
		if b.(uint64) != 0 {
			return "true"
		} else {
			return "false"
		}
	case string:
		if b.(string) == "false" || b.(string) == "0" || b.(string) == "" {
			return "false"
		} else {
			return "true"
		}
	case []byte:
		if s(b.(U1)) == "false" || s(b.(U1)) == "0" || s(b.(U1)) == "" {
			return "false"
		} else {
			return "true"
		}
	default:
		E("type error", tn(b), b)
	}
	return "false"
}

// string to bool
func sbo(v s) bool {
	if v == "true" {
		return true
	} else {
		return false
	}
}

// string to bool
func szbo(v U1) bool {
	if s(v) == "true" {
		return true
	} else {
		return false
	}
}

// bool to string bool
func bos(b bool) s {
	if b {
		return "true"
	} else {
		return "false"
	}
}

// encode flate compress;level [-2, 9];
func enflate(src []byte, level int, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	zw, err := flate.NewWriter(b, level)
	if err != nil {
		E("enflate error", err)
	}
	zw.Write(src)
	zw.Close()
	return b.Bytes()
}

// decode flate compress;
func deflate(src, outbuf []byte) []byte {
	if len(src) == 0 {
		return []byte{}
	}
	b := bytes.NewBuffer(src)
	zr := flate.NewReader(nil)
	if err := zr.(flate.Resetter).Reset(b, nil); err != nil {
		E("deflate error", err, "source flate length", len(src))
	}
	b2 := bytes.NewBuffer(outbuf)
	b2.Reset()
	outw := bufio.NewWriter(b2)
	if _, err := io.Copy(outw, zr); err != nil {
		E("deflate rror", err, "source flate length", len(src))
	}
	if err := zr.Close(); err != nil {
		E("deflate error", err, "source flate length", len(src))
	}
	return b2.Bytes()
}

// gzip compress;
func engz(data []byte, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset() //初始化后应该reset
	gzw := gzip.NewWriter(nil)
	defer gzw.Close()
	gzw.Write(data)
	gzw.Flush()
	return b.Bytes()
}

// gzip uncompress
func degz(data []byte, outbuf []byte) []byte {
	b := bytes.NewBuffer(nil)
	binary.Write(b, binary.LittleEndian, data)
	r, err := gzip.NewReader(b)
	if err != nil {
		return nil
	} else {
		//no size no use outbuf;
		defer r.Close()
		undatas, err := ioutil.ReadAll(r)
		if err != nil {
			return nil
		}
		return undatas
	}
}

func ensnappy(data, outbuf []byte) []byte {
	return snappy.Encode(outbuf, data)
}

// 解压byte
func desnappy(data, outbuf []byte) []byte {
	un, _ := snappy.Decode(outbuf, data)
	return un
}

// func enlz4(src, outbuf []byte) []byte {
// 	b := bytes.NewBuffer(outbuf)
// 	b.Reset()
// 	zw := lz4.NewWriter(b)
// 	zw.Write(src)
// 	zw.Close()
// 	return b.Bytes()
// }

// func delz4(src, outbuf []byte) []byte {
// 	wr := bytes.NewBuffer(outbuf)
// 	wr.Reset()
// 	var b *bytes.Reader
// 	b = bytes.NewReader(src)
// 	zr := lz4.NewReader(b)
// 	uncompressedSize, err := io.Copy(wr, zr)
// 	if err != nil {
// 		log.Println("Lz4Decode src", src)
// 		E(":Lz4Lz4Decode error")
// 	}
// 	unbs := wr.Bytes()
// 	if len(unbs) != int(uncompressedSize) {
// 		E(":error")
// 	}
// 	return unbs
// }

func enxz(src, outbuf []byte) []byte {
	b := bytes.NewBuffer(outbuf)
	b.Reset()
	w, err := xz.NewWriter(b)
	if err != nil {
		log.Fatalf("xz.NewWriter error %s", err)
	}
	if _, err := io.WriteString(w, string(src)); err != nil {
		log.Fatalf("WriteString error %s", err)
	}
	if err := w.Close(); err != nil {
		log.Fatalf("w.Close error %s", err)
	}
	return b.Bytes()
}

func dexz(src, outbuf []byte) []byte {
	if len(src) == 0 {
		return []byte{}
	}
	wr := bytes.NewBuffer(outbuf)
	wr.Reset()
	b := bytes.NewBuffer(src)
	xzr, xzre := xz.NewReader(b)
	if xzre != nil {
		log.Fatalf("NewReader error %s", xzre)
	}
	uncompressedSize, err := io.Copy(wr, xzr)
	if err != nil {
		log.Fatalf("io.Copy error %s", err)
	}
	unbs := wr.Bytes()
	if len(unbs) != int(uncompressedSize) {
		E(":error")
	}
	return unbs
}

func srnd(min int, maxs ...int) (outs string) {
	var max int = min
	if len(maxs) > 0 {
		max = maxs[0]
	}
	sublen := min + rand.Intn(max-min+1)
	outbs := make([]byte, 0, sublen)
	for i := 0; i < sublen; i++ {
		outbs = append(outbs, byte(32+rand.Intn(127-32)))
	}
	return string(outbs)
}

func zrnd(min int, maxs ...int) (out []byte) {
	var max int = min
	if len(maxs) > 0 {
		max = maxs[0]
	}
	size := min + rand.Intn(max-min+1)
	out = make([]byte, 0, size)
	for i := 0; i < size; i++ {
		out = append(out, byte(rand.Intn(256)))
	}
	return out
}

func zrndbuf(min int, max int, buf []byte) (outbt []byte) {
	zb := bytes.NewBuffer(buf)
	zb.Reset()
	size := min + rand.Intn(max-min+1)
	for i := 0; i < size; i++ {
		zb.WriteByte(byte(rand.Intn(256)))
	}
	return zb.Bytes()
}

// [0,1)
func frnd() f8 {
	return rand.Float64()
}

// [0,1)
func f4rnd() f4 {
	return rand.Float32()
}

// full int rand;
func Irnd() I {
	return rand.Intn(2)<<31 | rand.Int()
}

// full int64 rand;
func drnd() (out i8) {
	return rand.Int63n(2)<<63 | rand.Int63()
}

// full int rand;
func Irndn(n I) I {
	return rand.Intn(n)
}

// full int64 rand;
func drndn(n int64) (out i8) {
	return rand.Int63n(n)
}

// int  rand by range;
func Irndr(min, max int) (out I) {
	return min + rand.Intn(max-min)
}

// int64 rand by range;
func drndr(min, max int64) (out i8) {
	return min + rand.Int63n(max-min)
}

func urnd() (out u8) {
	return rand.Uint64()
}

func u4rnd() (out u4) {
	return rand.Uint32()
}

func Ilmax(vs ...I) I {
	ma := math.MinInt
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func Ulmax(vs ...U) U {
	ma := U(0)
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func I8max(vs ...i8) i8 {
	ma := i8min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func I4max(vs ...i4) i4 {
	ma := i4min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func I2max(vs ...i2) i2 {
	ma := i2min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func I1max(vs ...i1) i1 {
	ma := i1min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func U8max(vs ...u8) u8 {
	ma := u8min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}
func U4max(vs ...u4) u4 {
	ma := u4min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}
func U2max(vs ...u2) u2 {
	ma := u2min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

func U1max(vs ...u1) u1 {
	ma := u1min
	for _, v := range vs {
		if v > ma {
			ma = v
		}
	}
	return ma
}

// bytes to hex;
func zh(bs []byte) string {
	return hex.EncodeToString(bs)
}

func tcmp[A Sortable](a, b A) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

func Icmp(a, b int) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

func dDivCeilmp(a, b int8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func dcmp(a, b int64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func d4cmp(a, b int32) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func d2cmp(a, b int16) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func ddcmp(a, b int8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func Ucmp(a, b uint) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func uucmp(a, b uint8) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func u2cmp(a, b uint16) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func u4cmp(a, b uint32) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}
func ucmp(a, b uint64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	} else {
		return 0
	}
}

// any number to float64 bytes
func afz(v any, buf ...U1) (fz []byte) {
	if len(buf) > 0 {
		fz = buf[0]
	} else {
		fz = make([]byte, 8)
	}
	switch vv := v.(type) {
	case uint8:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint8))))
	case uint16:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint16))))
	case uint32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint32))))
	case uint64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint64))))
	case int8:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int8))))
	case int16:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int16))))
	case int32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int32))))
	case int64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int64))))
	case int:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(int))))
	case uint:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(uint))))
	case float32:
		binary.BigEndian.PutUint64(fz, math.Float64bits(float64(v.(float32))))
	case float64:
		binary.BigEndian.PutUint64(fz, math.Float64bits(v.(float64)))
	case bool:
		if vv {
			binary.BigEndian.PutUint64(fz, math.Float64bits(float64(1)))
		} else {
			binary.BigEndian.PutUint64(fz, math.Float64bits(float64(0)))
		}
	case []byte:
		ff := sf(string(v.([]byte)))
		binary.BigEndian.PutUint64(fz, math.Float64bits(ff))
	case string:
		ff := sf(v.(string))
		binary.BigEndian.PutUint64(fz, math.Float64bits(ff))
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return fz
}

// any number to float32 bytes
func af4z(v any, buf ...U1) (fz []byte) {
	if len(buf) > 0 {
		fz = buf[0]
	} else {
		fz = make([]byte, 4)
	}
	switch vv := v.(type) {
	case uint:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint))))
	case uint8:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint8))))
	case uint16:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint16))))
	case uint32:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint32))))
	case uint64:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(uint64))))
	case int:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int))))
	case int8:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int8))))
	case int16:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int16))))
	case int32:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int32))))
	case int64:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(int64))))
	case float32:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(float32))))
	case float64:
		binary.BigEndian.PutUint32(fz, math.Float32bits(float32(v.(float64))))
	case bool:
		if vv {
			binary.BigEndian.PutUint32(fz, math.Float32bits(float32(1)))
		} else {
			binary.BigEndian.PutUint32(fz, math.Float32bits(float32(0)))
		}
	case []byte:
		ff := sf4(string(v.([]byte)))
		binary.BigEndian.PutUint32(fz, math.Float32bits(ff))
	case string:
		ff := sf4(v.(string))
		binary.BigEndian.PutUint32(fz, math.Float32bits(ff))
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return fz
}

// string float to float64 bytes
func sfz(s0 s, buf ...U1) (z0 U1) {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 8))
	}
	ff := sf(s0)
	binary.BigEndian.PutUint64(buf[0], math.Float64bits(ff))
	return buf[0]
}

// string float to float64 bytes
func sf4z(s0 s, buf ...U1) (z0 U1) {
	if len(buf) == 0 {
		buf = append(buf, make(U1, 4))
	}
	ff := f4(sf(s0))
	binary.BigEndian.PutUint32(buf[0], math.Float32bits(ff))
	return buf[0]
}

// any number to float64 string
func afs(v any) (fs s) {
	switch vv := v.(type) {
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int8))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", v.(float64))
	case bool:
		if vv {
			return "1"
		}
		return "0"
	case []byte:
		return string(v.([]byte))
	case string:
		return v.(string)
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return "0"
}

// any number to float32 string
func af4s(v any) (fs s) {
	switch vv := v.(type) {
	case uint8:
		return fmt.Sprintf("%d", v.(uint8))
	case uint16:
		return fmt.Sprintf("%d", v.(uint16))
	case uint32:
		return fmt.Sprintf("%d", v.(uint32))
	case uint64:
		return fmt.Sprintf("%d", v.(uint64))
	case int8:
		return fmt.Sprintf("%d", v.(int8))
	case int16:
		return fmt.Sprintf("%d", v.(int16))
	case int32:
		return fmt.Sprintf("%d", v.(int8))
	case int64:
		return fmt.Sprintf("%d", v.(int64))
	case int:
		return fmt.Sprintf("%d", v.(int))
	case uint:
		return fmt.Sprintf("%d", v.(uint))
	case float32:
		return fmt.Sprintf("%g", v.(float32))
	case float64:
		return fmt.Sprintf("%g", float32(v.(float64)))
	case bool:
		if vv {
			return "1"
		}
		return "0"
	case []byte:
		val := zf4(vv)
		return fmt.Sprintf("%g", val)
	case string:
		val := sf4(vv)
		return fmt.Sprintf("%g", val)
	default:
		E("type error", reflect.TypeOf(v).String(), v)
	}
	return "0"
}

// quick sort multiple slices
func qsn[T Sortable](cmpf func(T, T) int, temp_get func(i int), item_set func(set_lefti, set_righti int), temp_restore func(i int), key []T, left, right int) {
	if right-left < 1 {
		return
	}
	p := (left + right) / 2
	temp := key[p]
	temp_get(p)
	i, j := left, right
	for i <= j {
		for j >= p && key[j] >= temp {
			j--
		}
		if j > p {
			key[p] = key[j]
			item_set(p, j)
			p = j
		}
		for i <= p && key[i] <= temp {
			i++
		}
		if i < p {
			key[p] = key[i]
			item_set(p, i)
			p = i
		}
	}
	key[p] = temp
	temp_restore(p)
	if p-left > 1 {
		qsn[T](cmpf, temp_get, item_set, temp_restore, key, left, p-1)
	}
	if right-p > 1 {
		qsn[T](cmpf, temp_get, item_set, temp_restore, key, p+1, right)
	}
}

// sort any slice;变为非递归应该更快
func qs[T any](cmpf func(a, b T) int, v []T) (o []T) {
	if len(v) < 1 {
		return o
	}
	left := 0
	right := len(v) - 1
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && cmpf(v[j], temp) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && cmpf(v[i], temp) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		qs[T](cmpf, v[left:p])
	}
	if right-p > 1 {
		qs[T](cmpf, v[p+1:right+1])
	}
	return v
}

// sort no recursive;
func quicksortnr[T any](cmpf func(a, b T) int, v0 []T) (o []T) {
	var vv [][]T
	vv = append(vv, v0)
	vvi := 0
	for vvi < len(vv) {
		v := vv[vvi]
		left := 0
		right := len(v) - 1
		if right <= left {
			vvi += 1
			continue
		}
		p := (left + right) / 2
		temp := v[p]
		i, j := left, right
		for i < j {
			for j > p && cmpf(v[j], temp) >= 0 {
				j--
			}
			if j > p {
				v[p] = v[j]
				p = j
			}
			for i < p && cmpf(v[i], temp) <= 0 {
				i++
			}
			if i < p {
				v[p] = v[i]
				p = i
			}
		}
		v[p] = temp
		vvi += 1
		if p-left > 1 {
			vv = append(vv, v[left:p])
		}
		if right-p > 1 {
			vv = append(vv, v[p+1:right+1])
		}
	}
	return v0
}

/*
// from ai quick sort multiple slices
func qsn[T Sortable](cmpf func(T, T) int, arr []T, left, right int, item_exchange func(set_lefti, set_righti int)) {
	if left >= right {
		return
	}
	// 分区，返回基准下标
	pivot := arr[right] // 选最右侧为基准
	i := left - 1       // 小于区边界
	for j := left; j < right; j++ {
		if cmpf(arr[j], pivot) <= 0 {
			i++
			arr[i], arr[j] = arr[j], arr[i]
			item_exchange(i, j)
		}
	}
	// 基准归位
	arr[i+1], arr[right] = arr[right], arr[i+1]
	qsn[T](cmpf, arr, left, i, item_exchange)
	qsn[T](cmpf, arr, i+2, right, item_exchange)
}

// from ai quick sort multiple slices
func qs[T any](cmpf func(T, T) int, arr []T, left, right int) {
	if left >= right {
		return
	}
	// 分区，返回基准下标
	pivot := arr[right] // 选最右侧为基准
	i := left - 1       // 小于区边界
	for j := left; j < right; j++ {
		if cmpf(arr[j], pivot) <= 0 {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	// 基准归位
	arr[i+1], arr[right] = arr[right], arr[i+1]
	qs[T](cmpf, arr, left, i)
	qs[T](cmpf, arr, i+2, right)
}
*/

// quick find asc sorted slice great than value;
func quickfdgt[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			b = true
			out = v0[monI]
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[st], in) > 0 {
					b = true
					out = v0[st]
				}
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else {
			break
		}
	}
	return out, b
}

// quick find asc sorted slice less than value;
func quickfdle[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			b = true
			out = v0[monI]
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[ed], in) < 0 {
					b = true
					out = v0[ed]
				}
				break
			}
		} else {
			break
		}
	}
	return out, b
}

// quick find asc sorted slice great than or equal value;
func quickfdgteq[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			b = true
			out = v0[monI]
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[st], in) > 0 {
					b = true
					out = v0[st]
				}
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else {
			b = true
			out = v0[monI]
			break
		}
	}
	return out, b
}

// quick find asc sorted slice less than or equal value;
func quickfdlteq[T any](cmpf func(a, b T) int, v0 []T, in T) (out T, b bool) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	for {
		if cmpf(v0[monI], in) > 0 {
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			b = true
			out = v0[monI]
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				if cmpf(v0[ed], in) < 0 {
					b = true
					out = v0[ed]
				}
				break
			}
		} else {
			b = true
			out = v0[monI]
			break
		}
	}
	return out, b
}

// quick find asc sorted slice equal value index;
func quickindex[T any](cmpf func(a, b T) int, v0 []T, in T) (index int) {
	st := 0
	ed := len(v0) - 1
	monI := (st + ed) / 2
	index = -1
	for {
		if cmpf(v0[monI], in) > 0 {
			ed = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else if cmpf(v0[monI], in) < 0 {
			st = monI
			monI = (st + ed) / 2
			if monI == st {
				break
			}
		} else {
			index = monI
			break
		}
	}
	return index
}

// string or bytes md5 16 bytes
func amd5(data any, buf ...byte) (out U1) {
	m5 := md5.New()
	switch a := data.(type) {
	case string:
		m5.Write(U1(a))
	case []byte:
		m5.Write(a)
	}
	return m5.Sum(buf)
}

// 32 hex chars
func amd5h(data any) (out s) {
	return zh(amd5(data))
}

// string or bytes sha1 20 bytes
func asha1(data any, buf ...byte) (bs []byte) {
	ha := sha1.New()
	switch a := data.(type) {
	case string:
		ha.Write(U1(a))
	case []byte:
		ha.Write(a)
	}
	return ha.Sum(buf)
}

// 40 hex chars
func asha1h(data any) (hex s) {
	return zh(asha1(data))
}

// string or bytes sha256 32 bytes
func asha256(data any, buf ...byte) (bs []byte) {
	ha := sha256.New()
	switch a := data.(type) {
	case string:
		ha.Write(U1(a))
	case []byte:
		ha.Write(a)
	}
	return ha.Sum(buf)
}

// 64 hex chars
func asha256h(data any) s {
	return zh(asha256(data))
}

// string or bytes sha512 64 bytes
func asha512(data any, buf ...byte) (bs []byte) {
	ha := sha512.New()
	switch a := data.(type) {
	case string:
		ha.Write(U1(a))
	case []byte:
		ha.Write(a)
	}
	return ha.Sum(buf)
}

// 128 hex chars
func asha512h(data any) s {
	return zh(asha512(data))
}

func hashd(v []byte) (ha i8) {
	return i8(hashu(v))
}

func hashu(v []byte) (ha u8) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return hash
}

func hashu7(v []byte) (ha u8) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 8) >> 8
}

func hashu6(v []byte) (ha u8) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 16) >> 16
}

func hashu5(v []byte) (ha u8) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return (hash << 24) >> 24
}

func hashu4(v []byte) (ha u4) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return hash
}

func hashu3(v []byte) (ha u4) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return (hash << 8) >> 8
}

func hashz8(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 56), byte(hash >> 48), byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz7(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 48), byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz6(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 40), byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz5(v []byte) (ha []byte) {
	var hash, seed uint64 = leu(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint64(v[i])
	}
	return []byte{byte(hash >> 32), byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz4(v []byte) (ha []byte) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return []byte{byte(hash >> 24), byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

func hashz3(v []byte) (ha []byte) {
	var hash, seed uint32 = leu4(v), 2505240915
	for i := 0; i < len(v); i++ {
		hash = (hash * seed) + uint32(v[i])
	}
	return []byte{byte(hash >> 16), byte(hash >> 8), byte(hash)}
}

// calc bkdr hash uint64;
func ahashu(key any) (hash uint64) {
	var k U1
	switch key.(type) {
	case U1:
		k = key.(U1)
	case s:
		k = U1(key.(s))
	default:
		E("error type", tn(key))
	}
	seed := uint64(6400948604298263857)
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	return hash
}

// calc bkdr hash 8 bytes;
func ahashz8(key any, buf []byte) (hashz []byte) {
	var k U1
	switch key.(type) {
	case U1:
		k = key.(U1)
	case s:
		k = U1(key.(s))
	default:
		E("error type", tn(key))
	}
	seed := uint64(2036606656180541346)
	hash := u8(0)
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	if buf != nil {
		hashz = buf
	} else {
		hashz = make([]byte, 8)
	}
	binary.BigEndian.PutUint64(hashz, hash)
	return hashz
}
func zhashh16(key any, buf []byte) (hashhex s) {
	return zh(ahashz8(key, buf))
}

// calc bkdr hash 16 bytes string;
func zhashus(key any) (hasret s) {
	var k U1
	switch key.(type) {
	case U1:
		k = key.(U1)
	case s:
		k = U1(key.(s))
	default:
		E("error type", tn(key))
	}
	seed := uint64(2036606656180541346)
	hash := u8(0)
	for i := 0; i < len(k); i++ {
		hash = (hash * seed) + uint64(k[i])
	}
	return us(hash)
}

func Isrnd(vs []int) (ret []int) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func Usrnd(vs []uint) (ret []uint) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func dsrnd(vs []int64) (ret []int64) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func usrnd(vs []uint64) (ret []uint64) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

func tsrnd[T any](vs []T) (ret []T) {
	for range len(vs) / 2 {
		i1 := rand.Intn(len(vs) / 2)
		i2 := rand.Intn(len(vs) / 2)
		vs[i1], vs[i2] = vs[i2], vs[i1]
	}
	return vs
}

// http request parameter;
func RequestGetParam(r *http.Request, name string) string {
	value2 := r.PostFormValue(name)
	if len(value2) > 0 {
		return value2
	}
	result := r.URL.Query().Get(name)
	return result
}

// star match text algorith,;
func sm(expr, str string) bool {
	//*aa*bb*  match   ddfffaadfdfdabbddsaf
	if expr == "*" && str != "" {
		return true
	}
	var expri, i int = 0, 0
	if si(expr, "*") == -1 {
		wls := ssp(expr, " ")
		for _, word := range wls {
			if strings.Index(str, word) == -1 {
				return false
			}
		}
		return true
	}
	for i < len(str) {
		if expr[expri] == '*' {
			expri += 1
			//get expr next text
			textendpos := expri
			for j := expri; j < len(expr); j++ {
				if expr[j] == '*' {
					break
				}
				textendpos += 1
			}
			if textendpos-expri == 0 {
				return true
			}
			//zuntil text in str
			if i == len(str) {
				return false
			}
			bfndtext := false
			for j := i; j < len(str); j++ {
				if str[j:j+(textendpos-expri)] == expr[expri:expri+(textendpos-expri)] {
					i = j + textendpos - expri
					bfndtext = true
					break
				}
			}
			if bfndtext == false {
				return false
			}
			expri = textendpos
			if expri == len(expr) && i < len(str) {
				return false
			}
		} else {
			//get expr next text
			textendpos := expri
			for j := expri; j < len(expr); j++ {
				if expr[j] == '*' {
					break
				}
				textendpos += 1
			}
			if textendpos-expri == 0 {
				return true
			}
			//zuntil text in str
			if str[i:i+(textendpos-expri)] == expr[expri:expri+(textendpos-expri)] {
				i = i + textendpos - expri
				expri = textendpos
				if textendpos == len(expr) {
					if i != len(str) {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	if expri+1 == len(expr) && expr[len(expr)-1] == '*' {
		return true
	}
	if expri != len(expr) {
		return false
	}
	return true
}

// sort dir entrys by name
func soren(v []fs.DirEntry) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && scmp(v[j].Name(), temp.Name()) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && scmp(v[i].Name(), temp.Name()) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		soren(v[left:p])
	}
	if right-p > 1 {
		soren(v[p+1 : right+1])
	}
}

type DirEntryInfo struct {
	die fs.DirEntry
	fi  fs.FileInfo
}

// dir entry list to dir entry file info list
func defi(des []fs.DirEntry) (fis []*DirEntryInfo) {
	for _, die := range des {
		fi, fie := die.Info()
		if fie == nil {
			fis = append(fis, &DirEntryInfo{die: die, fi: fi})
		}
	}
	return fis
}

// sort dir entrys by size
func sorfis(v []*DirEntryInfo) (oens []*DirEntryInfo) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && v[j].fi.Size() >= temp.fi.Size() {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && v[i].fi.Size() <= temp.fi.Size() {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorfis(v[left:p])
	}
	if right-p > 1 {
		sorfis(v[p+1 : right+1])
	}
	return v
}

// sort dir entrys by date
func sorfid(v []*DirEntryInfo) (oens []*DirEntryInfo) {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && v[j].fi.ModTime().Unix() >= temp.fi.ModTime().Unix() {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && v[i].fi.ModTime().Unix() <= temp.fi.ModTime().Unix() {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		sorfid(v[left:p])
	}
	if right-p > 1 {
		sorfid(v[p+1 : right+1])
	}
	return v
}

func appdir() string {
	appdir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

//scookie:name=value;...
func scookies(cookiestr string) (cks []*http.Cookie) {
	cookiels := strings.Split(cookiestr, ";")
	for _, ck := range cookiels {
		ck = strings.Trim(ck, " \r\n\t")
		if strings.Index(ck, "=") != -1 {
			name := ck[:strings.Index(ck, "=")]
			val := ck[strings.Index(ck, "=")+1:]
			cks = append(cks, &http.Cookie{Name: name, Value: val, Domain: "", Path: "/", Expires: time.Now().Add(365 * 24 * time.Hour)})
		}
	}
	return cks
}

// return name=value;...
func cookiess(cks []*http.Cookie) (cookiestr string) {
	for _, ck := range cks {
		cookiestr += ck.String() + ";"
	}
	return cookiestr
}

func urlctt(url s) (ctt U1) {
	post(url, nil, []string{"User-Agent", useragent,
		"Accept", "image/avif,image/webp,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5",
		"Accept-Encoding", "gzip, deflate, br, zstd", //, br, zstd",
		"Accept-Language", "zh-CN,zh;q=0.8,zh-TW;q=0.7,zh-HK;q=0.5,en-US;q=0.3,en;q=0.2",
		"Host", "zdic.net",
		"User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:136.0) Gecko/20100101 Firefox/136.0",
		"Referer", "https://zdic.net/css/main.css?v=1792995771",
	}, nil, 30*sec, 7200*sec, false, nil, nil, func(data []byte) error {
		ctt = append(ctt, data...)
		return nil
	}, nil, "")
	return ctt
}

// postdata group by name and data,data prefix "file://" is file; name has multi file add prefix "[]"; file data exsample: file://M:/sfsd/dsfdf/dsfdsf
func post(httpurl string, postdata []string, httpsendhead []string, cookie []*http.Cookie, contimeout, datatrantimeout time.Duration, onlyhead bool, checkheadf func(http.Header) bool, outbuf *bytes.Buffer, outf func(data []byte) error, speedf func(bs_sec, percent float64) error, proxyaddr string) (head http.Header, retcookie []*http.Cookie, httpretcode int, redilocation string) {
	if len(postdata)%2 != 0 {
		return http.Header{}, nil, 10, redilocation
	}
	if contimeout <= 0 {
		contimeout = 60 * time.Second
	}
	if datatrantimeout <= 0 {
		datatrantimeout = 36500 * 24 * 3600 * time.Second
	}
	var client *http.Client = nil
	if proxyaddr != "" {
		proxyURL, _ := url.Parse(proxyaddr)
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial: func(netw, addr string) (net.Conn, error) {
				c, err := net.DialTimeout(netw, addr, contimeout) //设置建立连接超时
				if err != nil {
					return nil, err
				}
				c.SetDeadline(time.Now().Add(datatrantimeout)) //设置发送接收数据超时
				return c, nil
			},
			Proxy: http.ProxyURL(proxyURL),
		},
		}
	} else {
		client = &http.Client{Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Dial: func(netw, addr string) (net.Conn, error) {
				c, err := net.DialTimeout(netw, addr, contimeout) //设置建立连接超时
				if err != nil {
					return nil, err
				}
				c.SetDeadline(time.Now().Add(datatrantimeout)) //设置发送接收数据超时
				return c, nil
			},
		},
		}
	}
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		redilocation = req.URL.String()
		return nil
	}
	// Create buffer
	buf := &bytes.Buffer{} // caveat IMO dont use this for large files, \
	// create a tmpfile and assemble your multipart from there (not tested)
	w := multipart.NewWriter(buf)
	postdatai := 0
	zbuf := make([]byte, 256*1024)
	stepcnt := f8(0)
	for postdatai < len(postdata) {
		if strings.HasPrefix(postdata[postdatai], "file://") && fie(postdata[postdatai][len("file://"):]) {
			stepcnt += 1
		}
		postdatai += 1
	}
	stepcnt += 1
	stepcur := f8(0)
	postdatai = 0
	for postdatai < len(postdata) {
		if strings.HasPrefix(postdata[postdatai+1], "file://") && fie(postdata[postdatai+1][len("file://"):]) {
			postdata[postdatai+1] = postdata[postdatai+1][len("file://"):]
			// Create file field
			fw, err := w.CreateFormFile(postdata[postdatai], filepath.Base(postdata[postdatai+1])) //这里的file很重要，必须和服务器端的FormFile一致
			if err != nil {
				dpr("httpost multipart CreateFormFile error:", err)
				return http.Header{}, nil, 11, redilocation
			}
			fd, err := os.Open(postdata[postdatai+1])
			if err != nil {
				dpr("httpost os.Open Error:", err)
				return http.Header{}, nil, 12, redilocation
			}
			defer fd.Close()
			fdi, fdie := fd.Stat()
			if fdie == nil {
				prems := i8(0)
				prebs := i8(0)
				for i := i8(0); i < fdi.Size(); i += 256 * 1024 {
					rdl := i8(256 * 1024)
					if i+rdl > fdi.Size() {
						rdl = fdi.Size() - i
					}
					_, rde := fd.Read(zbuf[:rdl])
					if rde == nil {
						_, wre := fw.Write(zbuf[:rdl])
						if wre == nil {
							dpr("httpost upload write to host error:", rde)
							return http.Header{}, nil, 13, redilocation
						}
						if nowmsec()-prems >= 3000 && speedf != nil {
							if speedf(f8(i-prebs)/3, 100/stepcnt*stepcur+100/stepcnt*f8(i)/f8(fdi.Size())) != nil {
								return http.Header{}, nil, 14, redilocation
							}
							prems = nowmsec()
							prebs = i
						}
					} else {
						dpr("httpost upload read file error:", rde)
						return http.Header{}, nil, 15, redilocation
					}
				}
			}
			stepcur += 1
			speedf(0, 100/stepcnt*stepcur)
		} else {
			//other post data
			w.WriteField(postdata[postdatai], postdata[postdatai+1])
		}
		postdatai += 2
		if postdatai >= len(postdata) {
			break
		}
	}
	// Important if you do not close the multipart writer you will not have a
	// terminating boundry
	w.Close()
	request, err := http.NewRequest("POST",
		httpurl,
		buf)

	if err != nil {
		log.Println(err)
		return http.Header{}, nil, 16, redilocation
	}
	//cookie := &http.Cookie{Name: "userId", Value: strconv.Itoa(12345)}
	if cookie != nil {
		for _, ck := range cookie {
			request.AddCookie(ck) //request中添加cookie
		}
	}
	//设置request的header
	request.Header.Set("Content-Type", w.FormDataContentType())
	httpsendheadi := 0
	haveacceptencoding := false
	bsetuseragent := false
	for httpsendheadi < len(httpsendhead) {
		if httpsendhead[httpsendheadi] == "Accept-Encoding" {
			haveacceptencoding = true
		}
		if httpsendhead[httpsendheadi] == "User-Agent" {
			bsetuseragent = true
		}
		if httpsendhead[httpsendheadi+1] != "" {
			request.Header.Set(httpsendhead[httpsendheadi], httpsendhead[httpsendheadi+1])
		}
		httpsendheadi += 2
		if httpsendheadi >= len(httpsendhead) {
			break
		}
	}
	if bsetuseragent == false {
		request.Header.Set("User-Agent", UserAgentRand())
	}
	if haveacceptencoding == false {
		request.Header.Set("Accept-Encoding", "gzip,deflate")
	}

	response, err := client.Do(request)
	if err != nil {
		log.Println(err)
		return http.Header{}, nil, 17, redilocation
	}
	defer client.CloseIdleConnections()
	defer response.Body.Close()
	if checkheadf != nil {
		chrl := checkheadf(response.Header) //map[string][]string
		if chrl == false {
			return response.Header, response.Cookies(), response.StatusCode, redilocation
		}
	}
	if onlyhead {
		return response.Header, response.Cookies(), response.StatusCode, redilocation
	} else {
		if response.Header.Get("Content-Encoding") == "" {
			lengthstr := response.Header.Get("Content-Length")
			if lengthstr == "" {
				prems := i8(0)
				prebs := i8(0)
				i := i8(0)
				for true {
					n, nerr := response.Body.Read(zbuf)
					if outbuf != nil {
						outbuf.Write(zbuf[:n])
					} else if outf != nil {
						wer := outf(zbuf[:n])
						if wer != nil {
							return response.Header, response.Cookies(), 18, redilocation
						}
					}
					i += i8(n)
					if n <= 0 {
						if nerr != nil && nerr.Error() != "EOF" {
							dpr("nerr", n, nerr)
						}
						if speedf != nil {
							speedf(0, 1)
						}
						break
					}
					if nowmsec()-prems >= 3000 && speedf != nil {
						if speedf(f8(i-prebs)/3, 100/stepcnt*stepcur) != nil {
							return response.Header, response.Cookies(), 19, redilocation
						}
						prems = nowmsec()
						prebs = i
					}
				}
				return response.Header, response.Cookies(), response.StatusCode, redilocation
			} else {
				length := sd(lengthstr)
				if length != 0 {
					prems := i8(0)
					prebs := i8(0)
					for i := i8(0); i < length; {
						n, nerr := response.Body.Read(zbuf)
						if outbuf != nil {
							outbuf.Write(zbuf[:n])
						} else if outf != nil {
							wer := outf(zbuf[:n])
							if wer != nil {
								return response.Header, response.Cookies(), 20, redilocation
							}
						}
						i += i8(n)
						if n <= 0 {
							if nerr != nil && nerr.Error() != "EOF" {
								dpr("nerr", n, nerr)
							}
							if speedf != nil {
								speedf(0, 1)
							}
							break
						}
						if nowmsec()-prems >= 3000 && speedf != nil {
							if speedf(f8(i-prebs)/3, 100/stepcnt*stepcur+100/stepcnt*f8(i)/f8(length)) != nil {
								return response.Header, response.Cookies(), 21, redilocation
							}
							prems = nowmsec()
							prebs = i
						}
					}
					return response.Header, response.Cookies(), response.StatusCode, redilocation
				} else {
					prems := i8(0)
					prebs := i8(0)
					i := i8(0)
					for true {
						n, nerr := response.Body.Read(zbuf)
						if outbuf != nil {
							outbuf.Write(zbuf[:n])
						} else if outf != nil {
							wer := outf(zbuf[:n])
							if wer != nil {
								return response.Header, response.Cookies(), 22, redilocation
							}
						}
						i += i8(n)
						if n <= 0 {
							if nerr != nil && nerr.Error() != "EOF" {
								dpr("nerr", n, nerr)
							}
							stepcur += 1
							if speedf != nil {
								speedf(0, 1)
							}
							break
						}
						if nowmsec()-prems >= 3000 && speedf != nil {
							speedf(f8(i-prebs)/3, 100/stepcnt*stepcur)
							prems = nowmsec()
							prebs = i
						}
					}
					return response.Header, response.Cookies(), response.StatusCode, redilocation
				}
			}
		} else {
			data, err := ioutil.ReadAll(response.Body)
			if err == nil {
				var undata []byte
				cttenna := strings.ToLower(response.Header.Get("Content-Encoding"))
				switch cttenna {
				case "gzip":
					undata = degz(data, zbuf)
				case "deflate":
					undata = deflate(data, zbuf)
				default:
					if outbuf != nil {
						outbuf.Write(data)
					} else if outf != nil {
						wer := outf(data)
						if wer != nil {
							return response.Header, response.Cookies(), 23, redilocation
						}
					}
					return response.Header, response.Cookies(), 24, redilocation
				}
				if outbuf != nil {
					outbuf.Write(undata)
				} else if outf != nil {
					wer := outf(undata)
					if wer != nil {
						return response.Header, response.Cookies(), 25, redilocation
					}
				}
				return response.Header, response.Cookies(), response.StatusCode, redilocation
			} else {
				return response.Header, response.Cookies(), 26, redilocation
			}
		}
	}
}

func HtmlScriptUntilEnd(src []CodeChar, p int, et string) (np int, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, ")")
			}
		case '[':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "]")
			}
		case '{':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "}")
			}
		case ')':
			if et == ")" {
				return np + 1, nil
			} else {
				np += 1
			}
		case ']':
			if et == "]" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '}':
			if et == "}" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '\'':
			if et == "'" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "\"") {
				np, err = HtmlScriptUntilEnd(src, np, "'")
			}
		case '"':
			if et == "\"" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "\"")
			}
		case '`':
			if et == "`" {
				return np + 1, nil
			}
			np += 1
			if !(et == "\"" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "`")
			}
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if et == "\"" {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		case '/':
			if np+1 < len(src) && src[np+1] == '/' {
				for np < len(src) && src[np] != '\n' {
					np += 1
				}
			} else if np+1 < len(src) && src[np+1] == '*' {
				np += 2
				for np+1 < len(src) && !(src[np] == '*' && src[np+1] == '/') {
					np += 1
				}
			}
		case '<':
			np += 1
			if !(et == "\"") {
				for np < len(src) && (src[np] == ' ' || src[np] == '\t' || src[np] == '\n') {
					np += 1
				}
				if np < len(src) && src[np] == '/' {
					tag := []byte{}
					for np < len(src) && (src[np] >= 'a' && src[np] <= 'z' || src[np] >= 'A' && src[np] <= 'Z') {
						tag = append(tag, src[np])
						np += 1
					}
					if slo(s(tag)) == "script" {
						for np < len(src) && src[np] != '>' {
							np += 1
						}
						if np < len(src) && src[np] == '>' {
							return np + 1, nil
						} else {
							return len(src), nil
						}
					}
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, err
		}
		if bytes.HasPrefix(src[np:], U1(et)) {
			return np + len(et), nil
		}
	}
	return np, err
}

// p tag < start
func HtmlUntilTagEnd(src []CodeChar, p int, et string) (np int, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlUntilTagEnd(src, np, ")")
			}
		case '[':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlUntilTagEnd(src, np, "]")
			}
		case '{':
			np += 1
			if !(et == "\"" || et == "`" || et == "'") {
				np, err = HtmlUntilTagEnd(src, np, "}")
			}
		case ')':
			if et == ")" {
				return np + 1, nil
			} else {
				np += 1
			}
		case ']':
			if et == "]" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '}':
			if et == "}" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '\'':
			if et == "'" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "\"") {
				np, err = HtmlScriptUntilEnd(src, np, "'")
			}
		case '"':
			if et == "\"" {
				return np + 1, nil
			}
			np += 1
			if !(et == "`" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "\"")
			}
		case '`':
			if et == "`" {
				return np + 1, nil
			}
			np += 1
			if !(et == "\"" || et == "'") {
				np, err = HtmlScriptUntilEnd(src, np, "`")
			}
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if et == "\"" {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		case '/':
			if np+1 < len(src) && src[np+1] == '/' {
				for np < len(src) && src[np] != '\n' {
					np += 1
				}
			} else if np+1 < len(src) && src[np+1] == '*' {
				np += 2
				for np+1 < len(src) && !(src[np] == '*' && src[np+1] == '/') {
					np += 1
				}
			}
		case '<':
			np += 1
			if !(et == "\"" || et == "`") {
				for np < len(src) && (src[np] == ' ' || src[np] == '\t' || src[np] == '\n') {
					np += 1
				}
				tag := []byte{}
				for np < len(src) && (src[np] >= 'a' && src[np] <= 'z' || src[np] >= 'A' && src[np] <= 'Z') {
					tag = append(tag, src[np])
					np += 1
				}
				if len(tag) > 0 {
					if slo(s(tag)) != "script" {
						np, err = HtmlUntilTagEnd(src, np, s(tag))
					} else {
						np, err = HtmlScriptUntilEnd(src, np, "")
					}
				} else {
					if np < len(src) && src[np] == '/' {
						np += 1
						for np < len(src) && (src[np] == ' ' || src[np] == '\t' || src[np] == '\n') {
							np += 1
						}
						tag := []byte{}
						for np < len(src) && (src[np] >= 'a' && src[np] <= 'z' || src[np] >= 'A' && src[np] <= 'Z') {
							tag = append(tag, src[np])
							np += 1
						}
						if s(tag) == et {
							for np < len(src) && src[np] != '>' {
								np += 1
							}
							if np < len(src) && src[np] == '>' {
								return np + 1, nil
							} else {
								return len(src), nil
							}
						}
					}
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, err
		}
		if bytes.HasPrefix(src[np:], U1(et)) {
			return np + len(et), nil
		}
	}
	return np, err
}

// url remove all svript;
func htmlRmScript(pagectt []byte) []byte {
	ind := regexp.MustCompile("(?ism)<noscript[^>]*>.*?</noscript>)").FindIndex(pagectt)
	if len(ind) == 2 {
		pagectt = append(pagectt[0:ind[0]], pagectt[ind[1]:]...)
	}
	for true {

		scriptpos := bytes.Index(pagectt, []byte("<script"))
		if scriptpos != -1 {
			scriptposbackup := scriptpos
			bokbreak := false
			for scriptpos < len(pagectt) {
				if pagectt[scriptpos] == '"' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '"' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else if pagectt[scriptpos] == '\'' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '\'' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else if pagectt[scriptpos] == '`' {
					scriptpos += 1
					for scriptpos < len(pagectt) {
						if pagectt[scriptpos] == '\\' {
							scriptpos += 2
						} else if pagectt[scriptpos] != '`' {
							scriptpos += 1
						} else {
							scriptpos += 1
							break
						}
					}
				} else {
					scriptpos += 1
					if scriptpos+len("</script>") < len(pagectt) && bytes.Compare(pagectt[scriptpos:scriptpos+len("</script>")], []byte("</script>")) == 0 {
						pagectt = append(pagectt[:scriptposbackup], pagectt[scriptpos+len("</script>"):]...)
						bokbreak = true
						break
					}
				}
			}
			if bokbreak == false && scriptpos >= len(pagectt) {
				pagectt = pagectt[:scriptposbackup]
				break
			}
		} else {
			break
		}
	}
	return pagectt
}

// tag_attr_regex:regex group 1 tagname, 2 attrname, 3 attrdata;
// url find tag attribute data;
// return group data:url_no_anchor, tag_name, attrib_name;
func htmlFindAttr(pageurl string, htmlctt_no_script []byte, tag_attr_regex *regexp.Regexp, attrdataurl bool, urltolocal func(string) string, tagattrdata *[][]string) (htmlcttnew []byte) {
	//loop find all tag and attr and data
	maes := tag_attr_regex.FindAllSubmatchIndex(htmlctt_no_script, -1)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		tagname := string(htmlctt_no_script[maes[i][2]:maes[i][3]])
		attrname := string(htmlctt_no_script[maes[i][4]:maes[i][5]])
		urlstr := string(htmlctt_no_script[maes[i][6]:maes[i][7]])
		urlstr = strings.Trim(urlstr, "\r\n\t ")
		if len(urlstr) > 0 {
			ued := -1
			url := ""
			if urlstr[0] == '\'' {
				if strings.Index(urlstr[1:], "'") != -1 {
					ued = strings.Index(urlstr[1:], "'")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			} else if urlstr[0] == '"' {
				if strings.Index(urlstr[1:], "\"") != -1 {
					ued = strings.Index(urlstr[1:], "\"")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			} else {
				if strings.Index(urlstr[1:], " ") != -1 && strings.Index(urlstr[1:], ">") != -1 {
					if strings.Index(urlstr[1:], " ") < strings.Index(urlstr[1:], ">") {
						ued = strings.Index(urlstr[1:], " ")
						url = urlstr[1 : ued+1]
					} else {
						ued = strings.Index(urlstr[1:], ">")
						url = urlstr[1 : ued+1]
					}
				} else if strings.Index(urlstr[1:], " ") != -1 {
					ued = strings.Index(urlstr[1:], " ")
					url = urlstr[1 : ued+1]
				} else if strings.Index(urlstr[1:], ">") != -1 {
					ued = strings.Index(urlstr[1:], ">")
					url = urlstr[1 : ued+1]
				}
			}
			if len(url) > 0 {
				if attrdataurl {
					fullurl := UrlAbs(url, pageurl)
					if strings.Index(fullurl, "#") != -1 {
						fullurl = fullurl[0:strings.Index(fullurl, "#")]
					}
					dpr("url, pageurl", url, pageurl, "fullurl", fullurl)
					*tagattrdata = append(*tagattrdata, []string{fullurl, tagname, attrname})
				} else {
					*tagattrdata = append(*tagattrdata, []string{url, tagname, attrname})
				}

				if urltolocal != nil {
					urllocal := urltolocal(url)
					dpr(url, urllocal)
					ed := zclo(htmlctt_no_script[maes[i][7]:])
					htmlctt_no_script = append(htmlctt_no_script[0:maes[i][6]], U1(urlstr[:1]+urllocal+urlstr[ued:])...)
					htmlctt_no_script = append(htmlctt_no_script, ed...)
				}

			}
		}
	}
	return htmlctt_no_script
}

var htmllinksres = []*regexp.Regexp{regexp.MustCompile("(?ism)<\\s*(a)\\s+[^>]*?(href)\\s*=(.*?)<\\s*/\\s*a\\s*>"), regexp.MustCompile("(?ism)<\\s*(img)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(frame)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(iframe)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(source)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(embed)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(object)\\s+[^>]*?(data)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(audio)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(video)\\s+[^>]*?(src)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(link)\\s+[^>]*?(href)\\s*=([^>]*)>"), regexp.MustCompile("(?ism)<\\s*(script)\\s+[^>]*?(src)\\s*=([^>]*)>")}

// html get all links;
// return group name order:url_no_anchor, tagname, attrname
func htmllinks(pageurl string, htmlctt_no_script []byte, urltolocal func(s) s) (totalnewurl [][]string, htmlcttnew U1) {
	var scriptfindurlre *regexp.Regexp = regexp.MustCompile(`(?ism)document\.location\.href\s*=\s*(['"][^<>\\\\ '"\(\)\n\r\t]+['"])`)
	maes := scriptfindurlre.FindAllSubmatchIndex(htmlctt_no_script, -1)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		mastr := string(htmlctt_no_script[maes[i][2]:maes[i][3]])
		urlstr := strings.Trim(mastr, " \r\n\t")
		urlstr = strings.ReplaceAll(urlstr, "\\/", "/")
		if strings.Index(urlstr, "\n") != -1 {
			continue
		}
		if len(urlstr) >= 512 {
			continue
		}
		urlstr = strings.Trim(urlstr[:], "\r\n\t ")
		if len(urlstr) > 0 {
			if urlstr[0] == '\'' {
				urlstr = urlstr[1:]
				if strings.Index(urlstr, "'") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, "'")]
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			} else if urlstr[0] == '"' {
				urlstr = urlstr[1:]
				if strings.Index(urlstr, "\"") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, "\"")]
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			} else {
				if strings.Index(urlstr, " ") != -1 && strings.Index(urlstr, ">") != -1 {
					if strings.Index(urlstr, " ") < strings.Index(urlstr, ">") {
						urlstr = urlstr[0:strings.Index(urlstr, " ")]
					} else {
						urlstr = urlstr[0:strings.Index(urlstr, ">")]
					}
				} else if strings.Index(urlstr, " ") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, " ")]
				} else if strings.Index(urlstr, ">") != -1 {
					urlstr = urlstr[0:strings.Index(urlstr, ">")]
				}
			}
			if len(urlstr) > 0 {
				fullurl := UrlAbs(urlstr, pageurl)
				if len(fullurl) < 512 && strings.HasPrefix(fullurl, "http://") || strings.HasPrefix(fullurl, "https://") {
					noanchorurl := fullurl
					if strings.Index(noanchorurl, "#") != -1 {
						noanchorurl = noanchorurl[0:strings.Index(noanchorurl, "#")]
					}
					totalnewurl = append(totalnewurl, []string{string(noanchorurl), "script", "document.location.href"})
				}
			}
		}
	}

	for tagreattri := 0; tagreattri < len(htmllinksres); tagreattri += 1 {
		htmlctt_no_script = htmlFindAttr(pageurl, htmlctt_no_script, htmllinksres[tagreattri], true, urltolocal, &totalnewurl)
		tagreattri += 1
		if tagreattri >= len(htmllinksres) {
			break
		}
	}
	return totalnewurl, htmlctt_no_script
}

// name funcs
// name funcs
// name check
func nack(name s) (o bool) {
	return regexp.MustCompile("[_a-zA-Z{Han}][_a-zA-Z{Han}0-9]*").MatchString(name)
}

// name std
func nastd(name s) (o s) {
	o = regexp.MustCompile("[^_a-zA-Z{Han}0-9]*").ReplaceAllString(name, "")
	if isd(o[0]) {
		o = "_" + o
	}
	return o
}

// name encode;
func naen(nameraw string) string {
	var newnbs []byte
	for i := 0; i < len(nameraw); i += 1 {
		if !(nameraw[i] == '_' || nameraw[i] >= 'a' && nameraw[i] <= 'z' || nameraw[i] >= 'A' && nameraw[i] <= 'Z' || nameraw[i] >= '0' && nameraw[i] <= '9') { //}|| nameraw[i] == '\\' || nameraw[i] == '/' || nameraw[i] == '|' || nameraw[i] == ':' || nameraw[i] == '*' || nameraw[i] == '?' || nameraw[i] == '<' || nameraw[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", nameraw[i]))...)
		} else {
			newnbs = append(newnbs, nameraw[i])
		}
	}
	return string(newnbs)
}

//var filenamestdre *regexp.Regexp = regexp.MustCompile("[ \\r\\t\\n:\\?\\\\\\/\\\"<>\\|\\*]+")

// // name std;
// func nastd(name string) string {
// 	nname := filenamestdre.ReplaceAllString(name, " ")
// 	newname := strings.Trim(nname, " \r\n\t")
// 	newname = strings.TrimRight(nname, ".")
// 	var newnbs []byte
// 	for i := 0; i < len(newname); i += 1 {
// 		if newname[i] >= 0 && newname[i] < 32 || newname[i] == 127 { //}|| newname[i] == '\\' || newname[i] == '/' || newname[i] == '|' || newname[i] == ':' || newname[i] == '*' || newname[i] == '?' || newname[i] == '<' || newname[i] == '>' {
// 			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", newname[i]))...)
// 		} else {
// 			newnbs = append(newnbs, newname[i])
// 		}
// 	}
// 	return strings.Trim(string(newnbs), " \r\n\t")
// }

// url string encode
func urlenc(name string) string {
	newnbs := U1{}
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	return string(newnbs)
}

// url string decode
func urldec(name string) string {
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return string(newnbs)
}

// url to file path
func urfp(url s) s {
	ls := ssp(url, "/")
	for i, v := range ls {
		ls[i] = urlenc(v)
	}
	if len(ls) > 0 && ls[len(ls)-1] == "" {
		ls = append(ls, "index.html")
	}
	return strings.Join(ls, "/")
}

// http url 抓取;linksm byte 0 no_download, 1 downloaded;
func httpSpider(linksm map[s]byte, down_url_regex s, savepath s, stop *bool, exist_skip bool) {
	down_url_regexre := regexp.MustCompile(down_url_regex)
	savepath = distd(savepath)
	pret := nowsec()
	for true {
		passcnt := 0
		for url, state := range linksm {
			if state != 0 {
				passcnt += 1
				continue
			}
			if nowsec()-pret > 10*60 {
				fiwmap(savepath+"wu_spidertask.urls", linksm)
			}
			up := savepath + urfp(url)
			outbf := bytes.NewBuffer(nil)
			trycnt := 0
			speedf := func(bps, pt float64) error {
				dpr("speed", sihu(bps)+"/s", "percent", frs(pt, 2)+"%")
				if stop != nil {
					if *stop == true {
						return errors.New("need stop error")
					}
				}
				return nil
			}
			if exist_skip && fie(up) {
				continue
			}
		retry:
			dpr("download", url)
			head, _, hcode, _ := post(url, nil, []s{"User-Agent", useragent}, nil, D32s, D32m, false, nil, outbf, nil, speedf, "")
			if hcode != 200 {
				if hcode < 100 {
					dpr("download error code", hcode)
					if stop != nil && *stop {
						break
					}
					time.Sleep(D32s)
					if stop != nil && *stop {
						break
					}
					goto retry
				} else {
					trycnt += 1
					if stop != nil && *stop {
						break
					}
					time.Sleep(D32s)
					if stop != nil && *stop {
						break
					}
					if trycnt < 3 { //<3 3 times;
						goto retry
					}
				}
			}
			dpr("download html size", len(outbf.Bytes()))
			if sii(head.Get("Content-Type"), "text/html") != -1 {
				dpr("htmlRmScript")
				outz := htmlRmScript(outbf.Bytes())
				dpr("htmllinks")
				links, newctt := htmllinks(url, outz, func(v s) s {
					return parel(v, up)
				})
				dpr("links count", len(links))
				for _, lk := range links {
					if linksm[lk[0]] == 0 {
						if down_url_regexre.MatchString(lk[0]) {
							linksm[lk[0]] = 0
						}
					}
				}
				fiw(up, newctt)
				linksm[url] = 1
				dpr("html write to file", up)
				break
			} else {
				fiw(up, outbf.Bytes())
				linksm[url] = 1
				dpr("html write to file", up)
			}
		}
		if stop != nil && *stop {
			break
		}
		if passcnt == len(linksm) {
			break
		} else {
			dpr("downloaded count", passcnt)
		}
	}
	fiwmap(savepath+"wu_spidertask.urls", linksm)
}

func absI(i I) I {
	if i < 0 {
		return -i
	}
	return i
}

func absd(i i8) i8 {
	if i < 0 {
		return -i
	}
	return i
}

func absd4(i i4) i4 {
	if i < 0 {
		return -i
	}
	return i
}

func absd2(i i2) i2 {
	if i < 0 {
		return -i
	}
	return i
}

func absdd(i i1) i1 {
	if i < 0 {
		return -i
	}
	return i
}

// byte is alpha to lower
func btlo(bt byte) (out byte) {
	if bt >= 'A' && bt <= 'Z' {
		return bt + 32
	}
	return bt
}

// string index insnsitive
func sii(v, f8 s) int {
	fi := 0
	if len(f8) > 0 {
		for i := 0; i < len(v); i += 1 {
			switch btlo(v[i]) - btlo(f8[fi]) {
			case 0:
				fi += 1
				if fi == len(f8) {
					return i + 1 - len(f8)
				}
			default:
				fi = 0
			}
		}
	}
	return -1
}

// bytes index insesitive
func zii(v, f8 U1) int {
	fi := 0
	if len(f8) > 0 {
		for i := 0; i < len(v); i += 1 {
			switch btlo(v[i]) - btlo(f8[fi]) {
			case 0:
				fi += 1
				if fi == len(f8) {
					return i + 1 - len(f8)
				}
			default:
				fi = 0
			}
		}
	}
	return -1
}

// string index insesitive -1 return 0
func sii0(src, fd s) int {
	fi := sii(src, fd)
	if fi == -1 {
		return 0
	}
	return fi
}

// string index insesitive -1 return find max length
func siim(src, fd s) int {
	fi := sii(src, fd)
	if fi == -1 {
		return len(fd)
	}
	return fi
}

// url data encode;
func uden(urldara string) string {
	for i := len(urldara) - 1; i >= 0; i-- {
		if urldara[i] >= 0 && urldara[i] <= 32 || urldara[i] >= 128 || urldara[i] == '/' || urldara[i] == '\\' || urldara[i] == ':' || urldara[i] == '?' || urldara[i] == '"' || urldara[i] == '%' || urldara[i] == '&' || urldara[i] == '=' || urldara[i] == '$' || urldara[i] == '#' || urldara[i] == '^' || urldara[i] == '{' || urldara[i] == '}' || urldara[i] == ',' || urldara[i] == ';' || urldara[i] == '+' {
			urldara = urldara[:i] + "%" + fmt.Sprintf("%02x", urldara[i]) + urldara[i+1:]
		}
	}
	return urldara
}

// url data decode
func udde(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '%' && i+3 <= len(name) && (name[i+1] >= '0' && name[i+1] <= '9' || name[i+1] >= 'a' && name[i+1] <= 'f' || name[i+1] >= 'A' && name[i+1] <= 'F') && (name[i+2] >= '0' && name[i+2] <= '9' || name[i+2] >= 'a' && name[i+2] <= 'f' || name[i+2] >= 'A' && name[i+2] <= 'F') {
			val, vale := strconv.ParseInt(name[i : i+3][1:], 16, 32)
			if vale == nil {
				name = name[:i] + string([]byte{byte(val)}) + name[i+3:]
			}
		}
	}
	return name
}

// url encode;
func urlen(url string) string {
	ls := strings.Split(url, "/")
	ns := []U1{}
	for _, ud := range ls {
		udn := U1{}
		udst := 0
		for {
			pc := strings.IndexAny(ud[udst:], "?&=;#/")
			if pc == -1 {
				udn = append(udn, U1(uden(ud[udst:]))...)
				break
			}
			udn = append(udn, U1(uden(ud[udst:udst+pc]))...)
			udn = append(udn, ud[udst+pc])
			udst = udst + pc + 1
		}
		ns = append(ns, udn)
	}
	return string(bytes.Join(ns, U1("/")))
}

// url decode
func urlde(url string) string {
	ls := strings.Split(url, "/")
	ns := []U1{}
	for _, ud := range ls {
		udn := U1{}
		udst := 0
		for {
			pc := strings.IndexAny(ud[udst:], "?&=;#/")
			if pc == -1 {
				udn = append(udn, U1(udde(ud[udst:]))...)
				break
			}
			udn = append(udn, U1(udde(ud[udst:udst+pc]))...)
			udn = append(udn, ud[udst+pc])
			udst = udst + pc + 1
		}
		ns = append(ns, udn)
	}
	return string(bytes.Join(ns, U1("/")))
}

// url std;
func ustd(url string) string {
	url = url[:sim(url, "#")]
	p0 := si(url, "://")
	if p0 != -1 {
		p1 := si(url[p0+3:], "/")
		if p1 == -1 {
			return slo(url[:p0+3]) + slo(url) + "/"
		} else {
			return slo(url[:p0+3]) + slo(url[p0+3:][:p1]) + regexp.MustCompile("[/]+").ReplaceAllString(url[p0+3:][p1:], "/")
		}
	} else {
		p1 := si(url, "/")
		if p1 == -1 {
			return "https://" + slo(url) + "/"
		} else {
			return "https://" + slo(url[:p1]) + regexp.MustCompile("[/]+").ReplaceAllString(url[p1:], "/")
		}
	}
}

func UrlHostReverse(url []byte) (out []byte) {
	//https://
	for i := 0; i < len(url); i += 1 {
		foundh := 0
		if zprei(url[i:], []byte("http://")) {
			foundh = 7
		} else if zprei(url[i:], []byte("https://")) {
			foundh = 8
		}
		if foundh > 0 {
			ust := i
			i += foundh
			segs := [][]byte{}
			beg := i
			st := i
			semi_gt_dot := 0
			for ; i < len(url); i += 1 {
				if url[i] == '.' {
					segs = append(segs, url[st:i])
					st = i + 1
				} else if url[i] == ':' {
					if len(segs) > 0 {
						semi_gt_dot = 1
					} else {
						semi_gt_dot = -1
					}
					segs = append(segs, url[st:i])
					st = i + 1
				} else if url[i] == '/' {
					segs = append(segs, url[st:i])
					break
				}
			}
			segs2 := [][]byte{}
			for i := len(segs) - 1; i >= 0; i -= 1 {
				segs2 = append(segs2, segs[i])
			}
			if semi_gt_dot == 0 {
				copy(url[beg:i], zjoin(segs2, '.'))
				zlo(url[ust:i])
				return url
			} else if semi_gt_dot == 1 {
				var rl []byte
				for i := 0; i < len(segs2); i += 1 {
					rl = append(rl, segs2[i]...)
					if i < len(segs2)-1 {
						if i == 0 {
							rl = append(rl, ':')
						} else {
							rl = append(rl, '.')
						}
					}
				}
				copy(url[beg:i], rl)
				zlo(url[ust:i])
				return url
			} else if semi_gt_dot == -1 {
				var rl []byte
				for i := 0; i < len(segs2); i += 1 {
					rl = append(rl, segs2[i]...)
					if i < len(segs2)-1 {
						if i == len(segs2)-2 {
							rl = append(rl, ':')
						} else {
							rl = append(rl, '.')
						}
					}
				}
				copy(url[beg:i], rl)
				zlo(url[ust:i])
				return url
			}
		}
	}
	return url
}

var homeurlre = regexp.MustCompile("(?is)^http[s]?://[a-zA-Z0-9\\-]+([.][a-zA-Z0-9\\-]+)+(:[0-9]{1,5})?/?$")

// is home url;
func IsHomeUrl(url string) bool {
	if homeurlre.MatchString(url) {
		return true
	}
	return false
}

// url home;
func UrlHome(url string) string {
	url = url[:sim(url, "#")]
	p0 := si(url, "://")
	if p0 != -1 {
		p1 := si(url[p0+3:], "/")
		if p1 == -1 {
			return slo(url[:p0+3]) + slo(url) + "/"
		} else {
			return slo(url[:p0+3]) + slo(url[p0+3:][:p1+1])
		}
	} else {
		p1 := si(url, "/")
		if p1 == -1 {
			return "https://" + slo(url) + "/"
		} else {
			return "https://" + slo(url[:p1+1])
		}
	}
}

// url home;
func UrlHost(url []byte) (host []byte) {
	ssi := zi(url, []byte("://"))
	si := zi(url[8:], U1("/"))
	if ssi != -1 && si != -1 {
		return url[ssi+3 : 8+si]
	} else if ssi != -1 {
		return url[ssi+3:]
	} else if si != -1 {
		return url[:8+si]
	} else {
		return url
	}
}

func DomainAllExts() (out []string) {
	for ext1, _ := range domainexts {
		for ext2, _ := range domainexts {
			out = append(out, "."+ext1+"."+ext2)
		}
	}
	for ext, _ := range domainexts {
		out = append(out, "."+ext)
	}
	return out
}

func UrlDomain(url []byte) (domain []byte) {
	ssi := zi(url, []byte("://"))
	si := zi(url[ssi+3:], []byte{'/'})
	if si != -1 {
		ed := len(url[:ssi+3+si])
		dotcnt := 0
		for i := ed - 1; i >= 0; i -= 1 {
			if url[i] == '.' {
				if dotcnt < 2 && domainexts[s(url[i+1:ed])] {
					dotcnt += 1
					ed = i
				} else {
					return url[i+1 : len(url[:ssi+3+si])]
				}
			} else if dotcnt == 0 && url[i] == ':' {
				si = i - (ssi + 3)
				ed = i
			} else if url[i] == '/' {
				if ssi+3+si >= 0 {
					return url[i+3 : len(url[:ssi+3+si])]
				} else {
					dpr("url have error", s(url))
					break
				}
			}
		}
	}
	return nil
}

// get ip v4 string;
func ip(a any) s {
	switch a.(type) {
	case s:
		return regexp.MustCompile("[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}").FindString(a.(s))
	case U1:
		return regexp.MustCompile("[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}.[0-9]{1,3}").FindString(s(a.(U1)))
	case u4:
		return fmt.Sprintf("%d.%d.%d.%d", itg[u4](a.(u4), 0, 8), itg[u4](a.(u4), 8, 8), itg[u4](a.(u4), 16, 8), itg[u4](a.(u4), 24, 8))
	default:
		E("type error:", tn(a), a)
	}
	return ""
}

// encode base64;
func b64(a any) s {
	switch a.(type) {
	case s:
		base64.StdEncoding.EncodeToString([]byte(a.(s)))
	case U1:
		base64.StdEncoding.EncodeToString([]byte(a.(U1)))
	default:
		E("type error", tn(a), a)
	}
	return ""
}

// decode base64
func deb64(a any) s {
	switch a.(type) {
	case s:
		base64.StdEncoding.DecodeString(a.(s))
	case U1:
		base64.StdEncoding.DecodeString(s(a.(U1)))
	default:
		E("type error", tn(a), a)
	}
	return ""
}

var z64enmap = []byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '_', '.'}

func zenb64(v U1) (out U1) { //bytes encode to base64;
	n := idc(len(v)*8, 6)
	tail := i8(len(v)*8) % 6
	out = make(U1, 0, n)
	if tail != 0 {
		v1 := zgetd(v, 0, tail)
		out = append(out, byte(z64enmap[v1]))
	}
	//wpr("encode base64 bytes", v, out)
	for i := tail; i < i8(len(v)*8); i += 6 {
		v1 := zgetd(v, i, i+6)
		//wpr("i, i+6", len(v), i, i+6, "v1", v1, "out", out)
		out = append(out, byte(z64enmap[v1]))
	}
	return out
}
func zdeb64(v U1) (out U1) { //bytes base64 decode;
	diff := i8(8 - ((len(v)-1)*6)%8)
	//wpr("base64 decode diff",diff,"len(v)",len(v), v, string(v))
	if diff > 6 {
		ppr("base64 value error")
		return nil
	}
	n := ((led(v)-1)*6 + diff) / 8
	out = make(U1, n)
	var outst, outed int64
	vi := 0
	for i := i8(0); i < led(out)*8; {
		outst = i
		outed = i + 6
		if i == 0 {
			outed = diff
			i += diff
		} else {
			i += 6
		}
		//wpr("decode base64","n",n,"i",i,"vi",vi,"outst",outst,"outed",outed,"diff",diff,"v[vi]", v[vi])
		switch v[vi] {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			//wpr("decode base64 val",i8(v[vi])-'0')
			zputd(out, outst, outed, i8(v[vi])-'0')
		case 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o', 'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z':
			//wpr("decode base64 val",10+i8(v[vi])-'a')
			zputd(out, outst, outed, 10+i8(v[vi])-'a')
		case 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z':
			//wpr("decode base64 val",36+i8(v[vi])-'A')
			zputd(out, outst, outed, 36+i8(v[vi])-'A')
		case '_':
			//wpr("decode base64 val",62)
			zputd(out, outst, outed, 62)
		case '.':
			//wpr("decode base64 val",63)
			zputd(out, outst, outed, 63)
		default:
			ppr("decode base64 error", vi, v[vi:])
			return nil
		}
		vi += 1
	}
	//wpr("decode base64 result bytes",out)
	return out
}

func Ib64(i I) U1 {
	return zenb64(Iz(i))
}
func b64I(v U1) I {
	return zI(zdeb64(v))
}
func Ub64(i U) U1 {
	return zenb64(Uz(i))
}
func b64U(v U1) U {
	return zU(zdeb64(v))
}
func db64(i i8) U1 {
	return zenb64(dz(i))
}
func b64d(v U1) i8 {
	return i8(binary.BigEndian.Uint64(zdeb64(v)))
}
func d4b64(i i4) U1 {
	return zenb64(d4z(i))
}
func b64d4(v U1) i4 {
	return i4(binary.BigEndian.Uint32(zdeb64(v)))
}
func d2b64(i i2) U1 {
	return zenb64(d2z(i))
}
func b64d2(v U1) i2 {
	return i2(binary.BigEndian.Uint16(zdeb64(v)))
}
func ddb64(i i1) U1 {
	return zenb64(ddz(i))
}
func b64dd(v U1) i1 {
	return i1(zdeb64(v)[0])
}
func ub64(i u8) U1 {
	return zenb64(uz(i))
}
func b64u(v U1) u8 {
	return binary.BigEndian.Uint64(zdeb64(v))
}
func u4b64(i u4) U1 {
	return zenb64(u4z(i))
}
func b64u4(v U1) u4 {
	return binary.BigEndian.Uint32(zdeb64(v))
}
func u2b64(i u2) U1 {
	return zenb64(u2z(i))
}
func b64u2(v U1) u2 {
	return binary.BigEndian.Uint16(zdeb64(v))
}
func uub64(i u1) U1 {
	return zenb64(uuz(i))
}
func b64uu(v U1) u1 {
	return zdeb64(v)[0]
}

// append many; as best not in one list avoid cover data error;
func am[T any](v []T, as ...any) []T {
	for _, a := range as {
		switch a.(type) {
		case T:
			v = append(v, a.(T))
		case []T:
			v = append(v, a.([]T)...)
		default:
			E("type error:", tn(a), a)
		}
	}
	return v
}

// append many new; as best not in one list avoid cover data error;
func amn[T any](v []T, as ...any) []T {
	l := len(v)
	for _, a := range as {
		switch a.(type) {
		case T:
			l += 1
		case []T:
			l += len(a.([]T))
		default:
			E("type error:", tn(a), a)
		}
	}
	n := make([]T, l)
	n = n[:0]
	n = append(n, v...)
	for _, a := range as {
		switch a.(type) {
		case T:
			n = append(n, a.(T))
		case []T:
			n = append(n, a.([]T)...)
		default:
			E("type error:", tn(a), a)
		}
	}
	return n
}

// bytes append many; as best not in one list avoid cover data error;
func zam(v []byte, as ...any) (ret []byte) {
	for _, a := range as {
		switch a.(type) {
		case byte:
			v = append(v, a.(byte))
		case []byte:
			v = append(v, a.([]byte)...)
		case string:
			v = zam(v, U1(a.(string)))
		case rune:
			rn := s([]rune{a.(rune)})
			v = zam(v, U1(rn))
		case int8:
			v = zam(v, byte(a.(int8)))
		case int16:
			v = zam(v, byte(a.(int16)>>8), byte(a.(int16)>>0))
		case int64:
			v = zam(v, byte(a.(int16)>>56), byte(a.(int16)>>48), byte(a.(int16)>>40), byte(a.(int16)>>32), byte(a.(int16)>>24), byte(a.(int16)>>16), byte(a.(int16)>>8), byte(a.(int16)>>0))
		case uint16:
			v = zam(v, byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		case uint32:
			v = zam(v, byte(a.(uint32)>>24), byte(a.(uint32)>>16), byte(a.(uint32)>>8), byte(a.(uint32)>>0))
		case uint64:
			v = zam(v, byte(a.(uint64)>>56), byte(a.(uint64)>>48), byte(a.(uint64)>>40), byte(a.(uint64)>>32), byte(a.(uint64)>>24), byte(a.(uint64)>>16), byte(a.(uint64)>>8), byte(a.(uint64)>>0))
		case bool:
			if a.(bool) {
				v = append(v, 1)
			} else {
				v = append(v, 0)
			}
		case float32:
			u4 := math.Float32bits(a.(float32))
			v = zam(v, byte(u4>>24), byte(u4>>16), byte(u4>>8), byte(u4>>0))
		case float64:
			u8 := math.Float64bits(a.(float64))
			v = zam(v, byte(u8>>56), byte(u8>>48), byte(u8>>40), byte(u8>>32), byte(u8>>24), byte(u8>>16), byte(u8>>8), byte(u8>>0))
		default:
			E("type error:", tn(a), a)
		}
	}
	return v
}

// quick sequence
type sequence[T any] struct {
	It []T
}

// new sequence;
func new_sequence[T any]() *sequence[T] {
	qs := &sequence[T]{}
	return qs
}

// new sequence values
func new_sequencev[T any](values ...T) *sequence[T] {
	qs := &sequence[T]{It: values}
	return qs
}

// unique insert
func (qs *sequence[T]) Insert(cmpf func(a T, b T) int, values ...T) (oqs *sequence[T]) {
	for _, value := range values {
		if len(qs.It) == 0 {
			qs.It = []T{value}
			continue
		}
		start := 0
		end := len(qs.It) - 1
		cur := end / 2
		for true {
			cmpr := cmpf(value, qs.It[cur])
			if cmpr < 0 {
				end = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2-1 >= start {
						cur = cur2 - 1
						end = cur
					} else {
						qs.It = append(qs.It[:cur*1+1], qs.It[cur*1:]...)
						qs.It[cur*1] = value
						goto insend
					}
				} else {
					cur = cur2
				}
			} else if cmpr > 0 {
				start = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2+1 <= end {
						cur = cur2 + 1
						start = cur
					} else {
						if (cur+1)*1+1 <= len(qs.It) {
							qs.It = append(qs.It[:(cur+1)*1+1], qs.It[(cur+1)*1:]...)
							qs.It[(cur+1)*1] = value
						} else {
							qs.It = append(qs.It, value)
						}
						goto insend
					}
				} else {
					cur = cur2
				}
			} else {
				goto insend
			}
		}
	insend:
	}
	return qs
}

func (qs *sequence[T]) Remove(cmpf func(a T, b T) int, values ...T) (oqs *sequence[T]) {
	for _, value := range values {
		if len(qs.It) == 0 {
			break
		}
		start := 0
		end := len(qs.It) - 1
		cur := end / 2
		for cur < len(qs.It) {
			cmpr := cmpf(value, qs.It[cur])
			if cmpr < 0 {
				end = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2-1 >= start {
						cur = cur2 - 1
						end = cur
					} else {
						goto rmend
					}
				} else {
					cur = cur2
				}
			} else if cmpr > 0 {
				start = cur
				cur2 := int(float64(start+end) / 2)
				if cur2 == cur {
					if cur2+1 <= end {
						cur = cur2 + 1
						start = cur
					} else {
						goto rmend
					}
				} else {
					cur = cur2
				}
			} else {
				qs.It = append(qs.It[:cur], qs.It[cur+1:]...)
				goto rmend
			}
		}
	rmend:
	}
	return qs
}

func (qs *sequence[T]) Index(cmpf func(a T, b T) int, value T) (index int) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return -1
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return -1
				}
			} else {
				cur = cur2
			}
		} else {
			return cur
		}
	}
	return index
}

func (qs *sequence[T]) IndexFloor(cmpf func(a T, b T) int, value T) (index int, beq bool) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return cur - 1, false
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return cur, false
				}
			} else {
				cur = cur2
			}
		} else {
			return cur, true
		}
	}
	return index, beq
}

func (qs *sequence[T]) IndexCeiling(cmpf func(a T, b T) int, value T) (index int, beq bool) {
	index = -1
	start := 0
	end := len(qs.It) - 1
	cur := end / 2
	for cur < len(qs.It) {
		cmpr := cmpf(value, qs.It[cur])
		if cmpr < 0 {
			end = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2-1 >= start {
					cur = cur2 - 1
					end = cur
				} else {
					return cur, false
				}
			} else {
				cur = cur2
			}
		} else if cmpr > 0 {
			start = cur
			cur2 := int(float64(start+end) / 2)
			if cur2 == cur {
				if cur2+1 <= end {
					cur = cur2 + 1
					start = cur
				} else {
					return cur + 1, false
				}
			} else {
				cur = cur2
			}
		} else {
			return cur, true
		}
	}
	return index, beq
}

func (qs *sequence[T]) Clear() {
	if qs != nil {
		qs.It = nil
	}
}

// amap start
type amap[K any, V any] struct {
	Root *sequence[*AmapItem[K, V]]
	// K2B  func(k K) []byte
	// B2K  func([]byte) K
}

type AmapItem[K any, V any] struct {
	ek []byte
	v  V
	bv bool
	i  *sequence[*AmapItem[K, V]]
}

func AmapCmp[K any, V any](a, b *AmapItem[K, V]) int {
	if a.ek[0] < b.ek[0] {
		return -1
	} else if a.ek[0] > b.ek[0] {
		return 1
	} else {
		return 0
	}
}

func AmapSame(a, b []byte) (nsame int) {
	al := 0
	bl := 0
	for true {
		if al >= len(a) {
			return nsame
		}
		if bl >= len(b) {
			return nsame
		}
		if a[al] == b[bl] {
			nsame += 1
			al += 1
			bl += 1
		} else {
			return nsame
		}
	}
	return nsame
}

func NewAmap[K any, V any]() *amap[K, V] {
	w := &amap[K, V]{}
	w.Root = new_sequencev[*AmapItem[K, V]]()
	// var v V
	// gob.Register(v)
	return w
}

func (w *amap[K, V]) Put(key K, val V) error {
	kb := w.KeyToBytes(key)
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if i == -1 {
			cur.Insert(AmapCmp[K, V], &AmapItem[K, V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&AmapItem[K, V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &AmapItem[K, V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &AmapItem[K, V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &AmapItem[K, V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if bytes.Compare(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

// func (w *amap[K, V]) Append[X any](key K, x X) error {
// 	kb := w.KeyToBytes(key)
// 	if len(kb) == 0 {
// 		return errors.New("key empty error")
// 	}
// 	cur := w.Root
// 	ke := kb
// 	for true {
// 		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
// 		if i == -1 {
// 			cur.Insert(AmapCmp[K, V], &AmapItem[K, V]{ek: ke, v: val, bv: true, i: nil})
// 			return nil
// 		} else {
// 			sn := AmapSame(ke, cur.It[i].ek)
// 			if sn == len(cur.It[i].ek) {
// 				if len(ke) == len(cur.It[i].ek) {
// 					var a any=cur.It[i].v
// 					switch a.(type) {
// 					case []X:
// 						a2:=any(append(a.([]X), x))
// 						cur.It[i].v=a2.(V)
// 					}
// 					cur.It[i].bv = true
// 					return nil
// 				} else {
// 					ke = ke[sn:]
// 					if cur.It[i].i == nil {
// 						im:=&AmapItem[K, V]{ek: ke, bv: true, i: nil}
// 						var a any=im.v
// 						switch a.(type) {
// 						case []X:
// 							a2:=any(append(a.([]X), x))
// 							im.v=a2.(V)
// 						}
// 						cur.It[i].i = new_sequencev(im)
// 						return nil
// 					}
// 					cur = cur.It[i].i
// 				}
// 			} else {
// 				if sn == len(ke) {
// 					on := &AmapItem[K, V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
// 					cur.It[i].ek = cur.It[i].ek[:sn]
// 					var a any=cur.It[i].v
// 					switch a.(type) {
// 					case []X:
// 						a2:=any(append(a.([]X), x))
// 						cur.It[i].v=a2.(V)
// 					}
// 					cur.It[i].bv = true
// 					cur.It[i].i = new_sequencev(on)
// 					return nil
// 				} else if sn < len(ke) {
// 					on := &AmapItem[K, V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
// 					nn := &AmapItem[K, V]{ek: ke[sn:], bv: true, i: nil}
// 						var a any=nn.v
// 						switch a.(type) {
// 						case []X:
// 							a2:=any(append(a.([]X), x))
// 							nn.v=a2.(V)
// 						}
// 					cur.It[i].ek = cur.It[i].ek[:sn]
// 					var df V
// 					cur.It[i].v = df
// 					cur.It[i].bv = false
// 					if bytes.Compare(on.ek, nn.ek) < 0 {
// 						cur.It[i].i = new_sequencev(on, nn)
// 					} else {
// 						cur.It[i].i = new_sequencev(nn, on)
// 					}
// 					return nil
// 				}
// 			}
// 		}
// 	}
// 	return errors.New("put data fail")
// }

func (w *amap[K, V]) MustGet(key K) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *amap[K, V]) Get(key K) (val V, er error) {
	kb := w.KeyToBytes(key)
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *amap[K, V]) Del(key K) error {
	kb := w.KeyToBytes(key)
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(AmapCmp[K, V], cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *amap[K, V]) Exist(key K) bool {
	kb := w.KeyToBytes(key)
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *amap[K, V]) Floor(key K) *AmapIterator[K, V] {
	kb := w.KeyToBytes(key)
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*AmapItemPos[K, V]
	for true {
		i, beq := cur.IndexFloor(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return NewAmapIterator[K, V](w, ip, cur.It[i].bv)
				} else {
					it := NewAmapIterator[K, V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
							it := NewAmapIterator[K, V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return NewAmapIterator[K, V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return NewAmapIterator[K, V](w, ip, false)
			}
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
					return NewAmapIterator[K, V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
							return NewAmapIterator[K, V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if bytes.Compare(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return NewAmapIterator[K, V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := NewAmapIterator[K, V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
						return NewAmapIterator[K, V](w, ip, false)
					}
				} else {
					ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
					it := NewAmapIterator[K, V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *amap[K, V]) Ceiling(key K) *AmapIterator[K, V] {
	kb := w.KeyToBytes(key)
	cur := w.Root
	ke := kb
	var ip []*AmapItemPos[K, V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &AmapItemPos[K, V]{qs: w.Root, i: 0})
			return NewAmapIterator[K, V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
				return NewAmapIterator[K, V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
					return NewAmapIterator[K, V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
							return NewAmapIterator[K, V](w, ip, false)
						}
						ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *amap[K, V]) Prematch(key K) *AmapPrematchIterator[K, V] {
	kb := w.KeyToBytes(key)
	return w.PrematchBytes(kb)
}

func (w *amap[K, V]) PrematchBytes(kb []byte) *AmapPrematchIterator[K, V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*AmapItemPos[K, V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := AmapSame(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
					ke = ke[sn:]
					return NewAmapPrematchIterator(w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &AmapItemPos[K, V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *amap[K, V]) KeyToBytes(k K) []byte {
	tpn := reflect.TypeOf(k).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, reflect.TypeOf(k).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, reflect.TypeOf(k).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(k).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(k).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(k).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(k).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(k).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(k).Bytes()
		return []byte(v)
	default:
		fmt.Println(tpn)
		//return w.K2B(k)
	}
	return nil
}

func (w *amap[K, V]) KeyFromBytes(b []byte) (k K) {
	tpn := reflect.TypeOf(k).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(bv))
			return k
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(bv))
			return k
		}
	case "uint":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(bv))
			return k
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(bv))
			return k
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(b[0]))
			return k
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(b[0]))
			return k
		}
	case "int16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(bv))
			return k
		}
	case "uint16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(bv))
			return k
		}
	case "int32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(bv))
			return k
		}
	case "uint32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(bv))
			return k
		}
	case "int64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetInt(int64(bv))
			return k
		}
	case "uint64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetUint(uint64(bv))
			return k
		}
	case "float32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return k
		}
	case "float64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&k).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return k
		}
	case "string":
		v := reflect.ValueOf(&k).Elem()
		v.SetString(string(b))
		return k
	case "[]uint8":
		v := reflect.ValueOf(&k).Elem()
		v.SetBytes(b)
		return k
	default:
		fmt.Println(tpn)
		//return w.B2K(b)
	}
	return k
}

func (w *amap[K, V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *amap[K, V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			panic("type error")
		}
	}
	return ov
}

func (w *amap[K, V]) Keys() (ks []K) {
	var k K
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, it.Key())
	}
	return ks
}

func (w *amap[K, V]) Range(itf func(k K) bool) {
	var k K
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *amap[K, V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *amap[K, V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *amap[K, V]) dirIter(dir *sequence[*AmapItem[K, V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *amap[K, V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*AmapItem[K, V]]) error
		getqs = func(qs *sequence[*AmapItem[K, V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*AmapItem[K, V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequencev[*AmapItem[K, V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &AmapItem[K, V]{ek: zclo(ek), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *amap[K, V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *amap[K, V]) dirIter2(dir *sequence[*AmapItem[K, V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *amap[K, V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*AmapItem[K, V]]) error
	getqs = func(qs *sequence[*AmapItem[K, V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*AmapItem[K, V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequencev[*AmapItem[K, V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &AmapItem[K, V]{ek: zclo(ek), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

type AmapPrematchIterator[K any, V any] struct {
	w  *amap[K, V]
	ip []*AmapItemPos[K, V]
	ke []byte
	bf bool
}

func NewAmapPrematchIterator[K any, V any](w *amap[K, V], ke []byte, ip []*AmapItemPos[K, V]) *AmapPrematchIterator[K, V] {
	ir := &AmapPrematchIterator[K, V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *AmapPrematchIterator[K, V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *AmapPrematchIterator[K, V]) Key() (k K) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, []byte(i.qs.It[i.i].ek)...)
	}
	return ir.w.KeyFromBytes(kb)
}

func (ir *AmapPrematchIterator[K, V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *AmapPrematchIterator[K, V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(AmapCmp[K, V], &AmapItem[K, V]{ek: []byte{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := AmapSame(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &AmapItemPos[K, V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &AmapItemPos[K, V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

type AmapItemPos[K any, V any] struct {
	qs *sequence[*AmapItem[K, V]]
	i  int
}

type AmapIterator[K any, V any] struct {
	w      *amap[K, V]
	ip     []*AmapItemPos[K, V]
	firstv bool
}

func NewAmapIterator[K any, V any](w *amap[K, V], ip []*AmapItemPos[K, V], firstv bool) *AmapIterator[K, V] {
	ir := &AmapIterator[K, V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *AmapIterator[K, V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *AmapIterator[K, V]) Key() (k K) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, []byte(i.qs.It[i.i].ek)...)
	}
	return ir.w.KeyFromBytes(kb)
}

func (ir *AmapIterator[K, V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *AmapIterator[K, V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &AmapItemPos[K, V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &AmapItemPos[K, V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *AmapIterator[K, V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &AmapItemPos[K, V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *AmapIterator[K, V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &AmapItemPos[K, V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

//amap end

//rune unicode umap unicode char map key value;

type umap[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*umitem[V]]
}

type umitem[V any] struct {
	ek []rune
	v  V
	bv bool
	i  *sequence[*umitem[V]]
}

func umitemfirstcmp[V any](a, b *umitem[V]) int {
	return umfirstcmp(a.ek, b.ek)
}

// string same count
func umsamecnt(a, b []rune) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func umfirstcmp(a, b []rune) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func umcmp(a, b []rune) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func umclone(us []rune) []rune {
	nus := make([]rune, len(us))
	copy(nus, us)
	return nus
}

func newumap[V any]() *umap[V] {
	w := &umap[V]{}
	w.Root = new_sequence[*umitem[V]]()
	return w
}

func (w *umap[V]) Put(kb []rune, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			cur.Insert(umitemfirstcmp, &umitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&umitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &umitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &umitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &umitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if umcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *umap[V]) MustGet(key []rune) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *umap[V]) Get(kb []rune) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *umap[V]) Del(kb []rune) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(umitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *umap[V]) Exist(kb []rune) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *umap[V]) Floor(kb []rune) *umiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*umiterp[V]
	for true {
		i, beq := cur.IndexFloor(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &umiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newumiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newumiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &umiterp[V]{qs: cur, i: i})
							it := newumiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newumiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newumiter[V](w, ip, false)
			}
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					return newumiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &umiterp[V]{qs: cur, i: i})
							return newumiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if umsamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newumiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newumiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						return newumiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					it := newumiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *umap[V]) Ceiling(key []rune) *umiter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*umiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &umiterp[V]{qs: w.Root, i: 0})
			return newumiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &umiterp[V]{qs: cur, i: i})
				return newumiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					return newumiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &umiterp[V]{qs: cur, i: i})
							return newumiter[V](w, ip, false)
						}
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *umap[V]) Prematch(kb []rune) *umpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*umiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(umitemfirstcmp, &umitem[V]{ek: []rune{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := umsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &umiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newumpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &umiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *umap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *umap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *umap[V]) Keys() (ks []string) {
	var k []rune
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, string(it.Key()))
	}
	return ks
}

func (w *umap[V]) Range(itf func(k []rune) bool) {
	var k []rune
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *umap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *umap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *umap[V]) dirIter(dir *sequence[*umitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, U1(s(dir.It[i].ek))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *umap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*umitem[V]]) error
		getqs = func(qs *sequence[*umitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*umitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*umitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &umitem[V]{ek: []rune(s(ek)), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *umap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *umap[V]) dirIter2(dir *sequence[*umitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, U1(s(dir.It[i].ek))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *umap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*umitem[V]]) error
	getqs = func(qs *sequence[*umitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*umitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*umitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &umitem[V]{ek: []rune(s(ek)), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *umap[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *umap[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		ipr(s(it.Key()), it.Val())
	}
}

type umiterp[V any] struct {
	qs *sequence[*umitem[V]]
	i  int
}

type umiter[V any] struct {
	w      *umap[V]
	ip     []*umiterp[V]
	firstv bool
}

func newumiter[V any](w *umap[V], ip []*umiterp[V], firstv bool) *umiter[V] {
	ir := &umiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *umiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *umiter[V]) Key() (k []rune) {
	kb := []rune{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *umiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *umiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *umiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *umiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &umiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type umpiter[V any] struct {
	w  *umap[V]
	ip []*umiterp[V]
	ke []rune
	bf bool
}

func newumpiter[V any](w *umap[V], ke []rune, ip []*umiterp[V]) *umpiter[V] {
	ir := &umpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *umpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *umpiter[V]) Key() (k []rune) {
	kb := []rune{}
	for _, i := range ir.ip {
		kb = append(kb, []rune(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *umpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *umpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(umitemfirstcmp[V], &umitem[V]{ek: []rune{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := umsamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &umiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &umiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of umap define

//u16map unicode char map key value;

type u16map[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*u16mitem[V]]
}

type u16mitem[V any] struct {
	ek []uint16
	v  V
	bv bool
	i  *sequence[*u16mitem[V]]
}

func u16mitemfirstcmp[V any](a, b *u16mitem[V]) int {
	return u16mfirstcmp(a.ek, b.ek)
}

// string same count
func u16msamecnt(a, b []uint16) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func u16mfirstcmp(a, b []uint16) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func u16mcmp(a, b []uint16) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func u16mclone(us []uint16) []uint16 {
	nus := make([]uint16, len(us))
	copy(nus, us)
	return nus
}

func u16mapnew[V any]() *u16map[V] {
	w := &u16map[V]{}
	w.Root = new_sequence[*u16mitem[V]]()
	return w
}

func (w *u16map[V]) Put(kb []uint16, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			cur.Insert(u16mitemfirstcmp, &u16mitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&u16mitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &u16mitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &u16mitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &u16mitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if u16mcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *u16map[V]) MustGet(key []uint16) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *u16map[V]) Get(kb []uint16) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *u16map[V]) Del(kb []uint16) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(u16mitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *u16map[V]) Exist(kb []uint16) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *u16map[V]) Floor(kb []uint16) *u16miter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*u16miterp[V]
	for true {
		i, beq := cur.IndexFloor(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &u16miterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newu16miter[V](w, ip, cur.It[i].bv)
				} else {
					it := newu16miter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &u16miterp[V]{qs: cur, i: i})
							it := newu16miter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newu16miter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newu16miter[V](w, ip, false)
			}
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					return newu16miter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &u16miterp[V]{qs: cur, i: i})
							return newu16miter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if u16msamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newu16miter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newu16miter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						return newu16miter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					it := newu16miter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *u16map[V]) Ceiling(key []uint16) *u16miter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*u16miterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &u16miterp[V]{qs: w.Root, i: 0})
			return newu16miter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &u16miterp[V]{qs: cur, i: i})
				return newu16miter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					return newu16miter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &u16miterp[V]{qs: cur, i: i})
							return newu16miter[V](w, ip, false)
						}
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *u16map[V]) Prematch(kb []uint16) *u16mpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*u16miterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(u16mitemfirstcmp, &u16mitem[V]{ek: []uint16{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := u16msamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &u16miterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newu16mpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &u16miterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *u16map[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *u16map[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *u16map[V]) Keys() (ks []string) {
	var k []uint16
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, string(utf16.Decode(it.Key())))
	}
	return ks
}

func (w *u16map[V]) Range(itf func(k []uint16) bool) {
	var k []uint16
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *u16map[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *u16map[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *u16map[V]) dirIter(dir *sequence[*u16mitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, U1(s(utf16.Decode(dir.It[i].ek)))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *u16map[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*u16mitem[V]]) error
		getqs = func(qs *sequence[*u16mitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*u16mitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*u16mitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &u16mitem[V]{ek: utf16.Encode([]rune(s(ek))), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *u16map[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *u16map[V]) dirIter2(dir *sequence[*u16mitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, U1(s(utf16.Decode(dir.It[i].ek)))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *u16map[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*u16mitem[V]]) error
	getqs = func(qs *sequence[*u16mitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*u16mitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*u16mitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &u16mitem[V]{ek: utf16.Encode([]rune(s(ek))), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *u16map[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *u16map[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		ipr(string(utf16.Decode(it.Key())), it.Val())
	}
}

type u16miterp[V any] struct {
	qs *sequence[*u16mitem[V]]
	i  int
}

type u16miter[V any] struct {
	w      *u16map[V]
	ip     []*u16miterp[V]
	firstv bool
}

func newu16miter[V any](w *u16map[V], ip []*u16miterp[V], firstv bool) *u16miter[V] {
	ir := &u16miter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *u16miter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *u16miter[V]) Key() (k []uint16) {
	kb := []uint16{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *u16miter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *u16miter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *u16miter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *u16miter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &u16miterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type u16mpiter[V any] struct {
	w  *u16map[V]
	ip []*u16miterp[V]
	ke []uint16
	bf bool
}

func newu16mpiter[V any](w *u16map[V], ke []uint16, ip []*u16miterp[V]) *u16mpiter[V] {
	ir := &u16mpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *u16mpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *u16mpiter[V]) Key() (k []uint16) {
	kb := []uint16{}
	for _, i := range ir.ip {
		kb = append(kb, []uint16(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *u16mpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *u16mpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(u16mitemfirstcmp[V], &u16mitem[V]{ek: []uint16{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := u16msamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &u16miterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &u16miterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of u16map define

//bytemap unicode char map key value;

type bytemap[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*bytemitem[V]]
}

type bytemitem[V any] struct {
	ek []byte
	v  V
	bv bool
	i  *sequence[*bytemitem[V]]
}

func bytemitemfirstcmp[V any](a, b *bytemitem[V]) int {
	return bytemfirstcmp(a.ek, b.ek)
}

// string same count
func bytemsamecnt(a, b []byte) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func bytemfirstcmp(a, b []byte) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func bytemcmp(a, b []byte) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func bytemclone(us []byte) []byte {
	nus := make([]byte, len(us))
	copy(nus, us)
	return nus
}

func newbytemap[V any]() *bytemap[V] {
	w := &bytemap[V]{}
	w.Root = new_sequence[*bytemitem[V]]()
	return w
}

func (w *bytemap[V]) Put(kb []byte, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			cur.Insert(bytemitemfirstcmp, &bytemitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&bytemitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &bytemitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &bytemitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &bytemitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if bytemcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *bytemap[V]) MustGet(key []byte) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *bytemap[V]) Get(kb []byte) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *bytemap[V]) Del(kb []byte) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(bytemitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *bytemap[V]) Exist(kb []byte) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *bytemap[V]) Floor(kb []byte) *bytemiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*bytemiterp[V]
	for true {
		i, beq := cur.IndexFloor(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newbytemiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newbytemiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
							it := newbytemiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newbytemiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newbytemiter[V](w, ip, false)
			}
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					return newbytemiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
							return newbytemiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if bytemsamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newbytemiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newbytemiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						return newbytemiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					it := newbytemiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *bytemap[V]) Ceiling(key []byte) *bytemiter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*bytemiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &bytemiterp[V]{qs: w.Root, i: 0})
			return newbytemiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
				return newbytemiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					return newbytemiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
							return newbytemiter[V](w, ip, false)
						}
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *bytemap[V]) Prematch(kb []byte) *bytempiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*bytemiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(bytemitemfirstcmp, &bytemitem[V]{ek: []byte{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := bytemsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newbytempiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &bytemiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *bytemap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *bytemap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "byte":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *bytemap[V]) Keys() (ks []string) {
	var k []byte
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, string(it.Key()))
	}
	return ks
}

func (w *bytemap[V]) Range(itf func(k []byte) bool) {
	var k []byte
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *bytemap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *bytemap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *bytemap[V]) dirIter(dir *sequence[*bytemitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *bytemap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*bytemitem[V]]) error
		getqs = func(qs *sequence[*bytemitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*bytemitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*bytemitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &bytemitem[V]{ek: ek, v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *bytemap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *bytemap[V]) dirIter2(dir *sequence[*bytemitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, dir.It[i].ek...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *bytemap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*bytemitem[V]]) error
	getqs = func(qs *sequence[*bytemitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*bytemitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*bytemitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &bytemitem[V]{ek: ek, v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *bytemap[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *bytemap[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		ipr(string(it.Key()), it.Val())
	}
}

type bytemiterp[V any] struct {
	qs *sequence[*bytemitem[V]]
	i  int
}

type bytemiter[V any] struct {
	w      *bytemap[V]
	ip     []*bytemiterp[V]
	firstv bool
}

func newbytemiter[V any](w *bytemap[V], ip []*bytemiterp[V], firstv bool) *bytemiter[V] {
	ir := &bytemiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *bytemiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *bytemiter[V]) Key() (k []byte) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *bytemiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *bytemiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *bytemiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *bytemiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &bytemiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type bytempiter[V any] struct {
	w  *bytemap[V]
	ip []*bytemiterp[V]
	ke []byte
	bf bool
}

func newbytempiter[V any](w *bytemap[V], ke []byte, ip []*bytemiterp[V]) *bytempiter[V] {
	ir := &bytempiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *bytempiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *bytempiter[V]) Key() (k []byte) {
	kb := []byte{}
	for _, i := range ir.ip {
		kb = append(kb, []byte(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *bytempiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *bytempiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(bytemitemfirstcmp[V], &bytemitem[V]{ek: []byte{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := bytemsamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &bytemiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &bytemiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of bytemap define

//string item smap unicode char map key value;

type smap[V any] struct { //实测在intel10代CPU i9-10885H 1400万百度条目插入又读取用时20秒速度70万一秒, 只插入用时11秒127.3万一秒,全部列举计数用时0.57秒;
	Root *sequence[*smitem[V]]
}

type smitem[V any] struct {
	ek []string
	v  V
	bv bool
	i  *sequence[*smitem[V]]
}

func smitemfirstcmp[V any](a, b *smitem[V]) int {
	return smfirstcmp(a.ek, b.ek)
}

// string same count
func smsamecnt(a, b []string) (nsame int) {
	le := min(len(a), len(b))
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	return samecnt
}

func smfirstcmp(a, b []string) int {
	if a[0] < b[0] {
		return -1
	} else if a[0] > b[0] {
		return 1
	} else {
		return 0
	}
}

func smcmp(a, b []string) int {
	le := min(len(a), len(b))
	if le == 0 {
		E("比较参数错误")
	}
	var samecnt int
	for i := 0; i < le; i += 1 {
		if a[i] == b[i] {
			samecnt += 1
		} else {
			break
		}
	}
	if samecnt == le {
		if len(a) > len(b) {
			return 1
		} else if len(a) < len(b) {
			return -1
		} else {
			return 0
		}
	} else {
		if a[samecnt] < b[samecnt] {
			return -1
		} else if a[samecnt] > b[samecnt] {
			return 1
		} else {
			E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
		}
	}
	E("不可能位置错误", "samecnt", samecnt, "a", a, "b", b)
	return 0
}

func smclone(us []string) []string {
	nus := make([]string, len(us))
	for i, v := range us {
		nus[i] = v
	}
	return nus
}

func newsmap[V any]() *smap[V] {
	w := &smap[V]{}
	w.Root = new_sequence[*smitem[V]]()
	return w
}

func (w *smap[V]) Put(kb []string, val V) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			cur.Insert(smitemfirstcmp, &smitem[V]{ek: ke, v: val, bv: true, i: nil})
			return nil
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					cur.It[i].v = val
					cur.It[i].bv = true
					return nil
				} else {
					ke = ke[sn:]
					if cur.It[i].i == nil {
						cur.It[i].i = new_sequencev(&smitem[V]{ek: ke, v: val, bv: true, i: nil})
						return nil
					}
					cur = cur.It[i].i
				}
			} else {
				if sn == len(ke) {
					on := &smitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					cur.It[i].ek = cur.It[i].ek[:sn]
					cur.It[i].v = val
					cur.It[i].bv = true
					cur.It[i].i = new_sequencev(on)
					return nil
				} else if sn < len(ke) {
					on := &smitem[V]{ek: cur.It[i].ek[sn:], v: cur.It[i].v, bv: cur.It[i].bv, i: cur.It[i].i}
					nn := &smitem[V]{ek: ke[sn:], v: val, bv: true, i: nil}
					cur.It[i].ek = cur.It[i].ek[:sn]
					var df V
					cur.It[i].v = df
					cur.It[i].bv = false
					if smcmp(on.ek, nn.ek) < 0 {
						cur.It[i].i = new_sequencev(on, nn)
					} else {
						cur.It[i].i = new_sequencev(nn, on)
					}
					return nil
				}
			}
		}
	}
	return errors.New("put data fail")
}

func (w *smap[V]) MustGet(key []string) (val V) {
	v, _ := w.Get(key)
	return v
}

func (w *smap[V]) Get(kb []string) (val V, er error) {
	if len(kb) == 0 {
		return val, errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return val, errors.New("not found")
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return cur.It[i].v, nil
					} else {
						return val, errors.New("not found")
					}
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							return val, errors.New("not found")
						}
						cur = cur.It[i].i
					} else {
						return val, errors.New("not found")
					}
				}
			} else {
				return val, errors.New("not found")
			}
		}
	}
	return val, errors.New("not found")
}

func (w *smap[V]) Del(kb []string) error {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return errors.New("not found")
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						if cur.It[i].i == nil {
							cur.It = cur.Remove(smitemfirstcmp, cur.It[i]).It
							return nil
						} else {
							var df V
							cur.It[i].v = df
							cur.It[i].bv = false
							return nil
						}
					} else {
						return errors.New("not found")
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			} else {
				return errors.New("not found")
			}
		}
	}
	return errors.New("not found")
}

func (w *smap[V]) Exist(kb []string) bool {
	if len(kb) == 0 {
		return false
	}
	cur := w.Root
	ke := kb
	for true {
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					if cur.It[i].bv {
						return true
					} else {
						return false
					}
				} else {
					ke = ke[sn:]
					cur = cur.It[i].i
				}
			}
		}
	}
	return false
}

// get max key invoke Prev after Floor(maxv);
func (w *smap[V]) Floor(kb []string) *smiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*smiterp[V]
	for true {
		i, beq := cur.IndexFloor(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &smiterp[V]{qs: cur, i: i})
				if cur.It[i].i == nil {
					return newsmiter[V](w, ip, cur.It[i].bv)
				} else {
					it := newsmiter[V](w, ip, false)
					it.prevMax()
					if len(it.ip)-1 >= 0 && it.ip[len(it.ip)-1].i >= 0 && it.ip[len(it.ip)-1].i == len(it.ip[len(it.ip)-1].qs.It) {
						if len(ip)-1 > 0 && i+1 < len(cur.It) {
							ip = ip[:len(ip)-1]
							i += 1
							ip = append(ip, &smiterp[V]{qs: cur, i: i})
							it := newsmiter[V](w, ip, false)
							return it
						}
					}
					return it
				}
			} else {
				if len(ip)-1 >= 0 && ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv {
					return newsmiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
				}
				return newsmiter[V](w, ip, false)
			}
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					return newsmiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &smiterp[V]{qs: cur, i: i})
							return newsmiter[V](w, ip, cur.It[i].bv)
						}
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				if smsamecnt(cur.It[i].ek, ke) > 0 {
					if i-1 >= 0 {
						i -= 1
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						if ip[len(ip)-1].qs.It[ip[len(ip)-1].i].i == nil {
							return newsmiter[V](w, ip, ip[len(ip)-1].qs.It[ip[len(ip)-1].i].bv)
						} else {
							it := newsmiter[V](w, ip, false)
							it.prevMax()
							return it
						}
					} else {
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						return newsmiter[V](w, ip, false)
					}
				} else {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					it := newsmiter[V](w, ip, false)
					it.prevMax()
					return it
				}
				return nil
			}
		}
	}
	return nil
}

// get max key invoke Next after Ceiling(minv);
func (w *smap[V]) Ceiling(key []string) *smiter[V] {
	kb := key
	cur := w.Root
	ke := kb
	var ip []*smiterp[V]
	if len(kb) == 0 {
		if len(cur.It) > 0 {
			ip = append(ip, &smiterp[V]{qs: w.Root, i: 0})
			return newsmiter[V](w, ip, cur.It[0].bv)
		} else {
			return nil
		}
	}
	for true {
		i, beq := cur.IndexCeiling(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if beq == false {
			if i >= 0 && i < len(cur.It) {
				ip = append(ip, &smiterp[V]{qs: cur, i: i})
				return newsmiter[V](w, ip, cur.It[i].bv)
			} else {
				return nil
			}
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if len(ke) == len(cur.It[i].ek) {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					return newsmiter[V](w, ip, cur.It[i].bv)
				} else {
					if sn >= 1 {
						ke = ke[sn:]
						if cur.It[i].i == nil {
							ip = append(ip, &smiterp[V]{qs: cur, i: i})
							return newsmiter[V](w, ip, false)
						}
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *smap[V]) Prematch(kb []string) *smpiter[V] {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	var ip []*smiterp[V]
	for true {
		if len(ke) == 0 {
			return nil
		}
		i := cur.Index(smitemfirstcmp, &smitem[V]{ek: []string{ke[0]}})
		if i == -1 {
			return nil
		} else {
			sn := smsamecnt(ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ip = append(ip, &smiterp[V]{qs: cur, i: i})
					ke = ke[sn:]
					return newsmpiter[V](w, ke, ip)
				} else {
					if cur.It[i].i != nil {
						ip = append(ip, &smiterp[V]{qs: cur, i: i})
						ke = ke[sn:]
						cur = cur.It[i].i
					} else {
						return nil
					}
				}
			} else {
				return nil
			}
		}
	}
	return nil
}

func (w *smap[V]) ValToBytes(v V) []byte {
	tpn := reflect.TypeOf(v).String()
	switch tpn {
	case "int":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "uint":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, reflect.TypeOf(v).Bits()/8)
		if len(vb) == 8 {
			binary.BigEndian.PutUint64(vb, uint64(v))
		} else {
			binary.BigEndian.PutUint32(vb, uint32(v))
		}
		return vb
	case "int8":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "uint8", "byte":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 1)
		vb[0] = byte(v)
		return vb
	case "int16":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "uint16":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 2)
		binary.BigEndian.PutUint16(vb, uint16(v))
		return vb
	case "int32":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "uint32":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, uint32(v))
		return vb
	case "int64":
		v := reflect.ValueOf(v).Int()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "uint64":
		v := reflect.ValueOf(v).Uint()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, uint64(v))
		return vb
	case "float32":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 4)
		binary.BigEndian.PutUint32(vb, math.Float32bits(float32(v)))
		return vb
	case "float64":
		v := reflect.ValueOf(v).Float()
		vb := make([]byte, 8)
		binary.BigEndian.PutUint64(vb, math.Float64bits(float64(v)))
		return vb
	case "string":
		v := reflect.ValueOf(v).String()
		return []byte(v)
	case "[]uint8":
		v := reflect.ValueOf(v).Bytes()
		return []byte(v)
	default:
		var bf bytes.Buffer
		je := gob.NewEncoder(&bf).Encode(&v)
		if je == nil {
			return bf.Bytes()
		} else {
			panic(tpn)
		}
	}
	return nil
}

func (w *smap[V]) ValFromBytes(b []byte) (ov V) {
	tpn := reflect.TypeOf(ov).String()
	switch tpn {
	case "int":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		} else if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(b[0]))
			return ov
		}
	case "uint8":
		if len(b) == 1 {
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(b[0]))
			return ov
		}
	case "int16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint16":
		if len(b) == 2 {
			bv := binary.BigEndian.Uint16(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "int64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetInt(int64(bv))
			return ov
		}
	case "uint64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetUint(uint64(bv))
			return ov
		}
	case "float32":
		if len(b) == 4 {
			bv := binary.BigEndian.Uint32(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(float64(math.Float32frombits(bv)))
			return ov
		}
	case "float64":
		if len(b) == 8 {
			bv := binary.BigEndian.Uint64(b)
			v := reflect.ValueOf(&ov).Elem()
			v.SetFloat(math.Float64frombits(bv))
			return ov
		}
	case "string":
		v := reflect.ValueOf(&ov).Elem()
		v.SetString(string(b))
		return ov
	case "[]uint8":
		v := reflect.ValueOf(&ov).Elem()
		v.SetBytes(b)
		return ov
	default:
		bf := bytes.NewBuffer(b)
		er := gob.NewDecoder(bf).Decode(&ov)
		if er == nil {
			return ov
		} else {
			E("type error", tn(ov), ov)
		}
	}
	return ov
}

func (w *smap[V]) Keys() (ks [][]string) {
	var k []string
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		ks = append(ks, it.Key())
	}
	return ks
}

func (w *smap[V]) Range(itf func(k []string) bool) {
	var k []string
	it := w.Ceiling(k)
	for it != nil && it.Next() {
		if itf(it.Key()) == false {
			break
		}
	}
}

func (w *smap[V]) Clear() {
	if w != nil {
		w.Root.Clear()
	}
}

func (w *smap[V]) ToFile(file string, val2bsf func(v V) []byte) error {
	sf, sfe := os.OpenFile(file, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if sfe == nil {
		var b []byte
		w.dirIter(w.Root, &b, val2bsf, sf)
		if len(b) > 0 {
			b2 := enflate(b, 1, nil)
			sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
			sf.Write(b2)
		}
		sf.Close()
	}
	return sfe
}

func (w *smap[V]) dirIter(dir *sequence[*smitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *os.File) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, U1(sjoin(dir.It[i].ek, "\t"))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *smap[V]) FromFile(file string, bs2valf func([]byte) V) (er error) {
	sf, sfe := os.OpenFile(file, os.O_RDONLY, 0666)
	if sfe == nil {
		buf := make([]byte, 128*1024*1024)
		rdn, rde := sf.Read(buf[:4])
		if rde != nil {
			return rde
		}
		buf2 := buf[:rdn]
		le := binary.BigEndian.Uint32(buf2[:4])
		rdn, rde = sf.Read(buf[:le])
		if rde != nil {
			return rde
		}
		buf3 := deflate(buf[:le], nil)
		buf3i := 0
		var getqs func(qs *sequence[*smitem[V]]) error
		getqs = func(qs *sequence[*smitem[V]]) error {
			if buf3i >= len(buf3) {
				rdn, rde := sf.Read(buf[:4])
				if rde != nil {
					return rde
				}
				buf2 := buf[:rdn]
				le := binary.BigEndian.Uint32(buf2[:4])
				rdn, rde = sf.Read(buf[:le])
				if rde != nil {
					return rde
				}
				buf3 = deflate(buf[:le], nil)
				buf3i = 0
			}
			itcnt := int(buf3[buf3i]) + 1
			buf3i += 1
			for i := 0; i < itcnt; i += 1 {
				ekl := int(buf3[buf3i])
				ek := buf3[buf3i+1 : buf3i+1+ekl]
				var bv bool
				if buf3[buf3i+1+ekl]&1 != 0 {
					bv = true
				}
				var vi *sequence[*smitem[V]]
				if buf3[buf3i+1+ekl]&0b10 != 0 {
					vi = new_sequence[*smitem[V]]()
				}
				vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
				vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
				var v V
				if bs2valf != nil {
					v = bs2valf(vb)
				} else {
					v = w.ValFromBytes(vb)
				}
				on := &smitem[V]{ek: ssp(s(ek), "\t"), v: v, bv: bv, i: vi}
				qs.It = append(qs.It, on)
				buf3i += 1 + ekl + 4 + vbl
			}
			for k := 0; k < itcnt; k += 1 {
				if qs.It[k].i != nil {
					getqs(qs.It[k].i)
				}
			}
			return nil
		}
		er = getqs(w.Root)

		sf.Close()
	}
	return sfe
}

func (w *smap[V]) ToBytes(val2bsf func(v V) []byte) (obs []byte) {
	var sf bytes.Buffer
	var b []byte
	if w == nil {
		return nil
	}
	w.dirIter2(w.Root, &b, val2bsf, &sf)
	if len(b) > 0 {
		b2 := enflate(b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
	}
	return sf.Bytes()
}

func (w *smap[V]) dirIter2(dir *sequence[*smitem[V]], b *[]byte, val2bsf func(v V) []byte, sf *bytes.Buffer) (er error) {
	*b = append(*b, byte(len(dir.It)-1))
	for i := 0; i < len(dir.It); i += 1 {
		*b = append(*b, byte(len(dir.It[i].ek)))
		*b = append(*b, U1(sjoin(dir.It[i].ek, "\t"))...)
		var bv byte
		if dir.It[i].bv {
			bv = 1
		}
		if dir.It[i].i != nil {
			bv |= 0b10
		}
		*b = append(*b, bv)
		var vb []byte
		if val2bsf != nil {
			vb = val2bsf(dir.It[i].v)
		} else {
			vb = w.ValToBytes(dir.It[i].v)
		}
		*b = append(*b, byte(len(vb)>>16))
		*b = append(*b, byte(len(vb)>>8))
		*b = append(*b, byte(len(vb)>>0))
		*b = append(*b, vb...)
	}
	if len(*b) >= 32*1024*1024 {
		b2 := enflate(*b, 1, nil)
		sf.Write([]byte{byte(len(b2) >> 24), byte(len(b2) >> 16), byte(len(b2) >> 8), byte(len(b2) >> 0)})
		sf.Write(b2)
		*b = (*b)[:0]
	}
	for i := 0; i < len(dir.It); i += 1 {
		if dir.It[i].i != nil {
			w.dirIter2(dir.It[i].i, b, val2bsf, sf)
		}
	}
	return er
}

func (w *smap[V]) FromBytes(buf []byte, bs2valf func([]byte) V) (er error) {
	if w == nil {
		return nil
	}
	le := binary.BigEndian.Uint32(buf[:4])
	buf3 := deflate(buf[4:4+le], nil)
	bufi := 4 + int(le)
	buf3i := 0
	var getqs func(qs *sequence[*smitem[V]]) error
	getqs = func(qs *sequence[*smitem[V]]) error {
		if buf3i >= len(buf3) {
			if bufi+4 >= len(buf) {
				return nil
			}
			le := binary.BigEndian.Uint32(buf[bufi : bufi+4])
			buf3 = deflate(buf[bufi+4:bufi+4+int(le)], nil)
			bufi += 4 + int(le)
			buf3i = 0
		}
		itcnt := int(buf3[buf3i]) + 1
		buf3i += 1
		for i := 0; i < itcnt; i += 1 {
			ekl := int(buf3[buf3i])
			ek := buf3[buf3i+1 : buf3i+1+ekl]
			var bv bool
			if buf3[buf3i+1+ekl]&1 != 0 {
				bv = true
			}
			var vi *sequence[*smitem[V]]
			if buf3[buf3i+1+ekl]&0b10 != 0 {
				vi = new_sequence[*smitem[V]]()
			}
			vbl := int(buf3[buf3i+1+ekl+1])<<16 | int(buf3[buf3i+1+ekl+2])<<8 | int(buf3[buf3i+1+ekl+3])<<0
			vb := buf3[buf3i+1+ekl+4 : buf3i+1+ekl+4+vbl]
			var v V
			if bs2valf != nil {
				v = bs2valf(vb)
			} else {
				v = w.ValFromBytes(vb)
			}
			on := &smitem[V]{ek: ssp(s(ek), "\t"), v: v, bv: bv, i: vi}
			qs.It = append(qs.It, on)
			buf3i += 1 + ekl + 4 + vbl
		}
		for k := 0; k < itcnt; k += 1 {
			if qs.It[k].i != nil {
				getqs(qs.It[k].i)
			}
		}
		return nil
	}
	er = getqs(w.Root)
	return er
}

func (w *smap[V]) Count() (n int) {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		n += 1
	}
	return n
}

func (w *smap[V]) Print() {
	it := w.Ceiling(nil)
	for it != nil && it.Next() {
		pr(it.Key(), it.Val())
	}
}

type smiterp[V any] struct {
	qs *sequence[*smitem[V]]
	i  int
}

type smiter[V any] struct {
	w      *smap[V]
	ip     []*smiterp[V]
	firstv bool
}

func newsmiter[V any](w *smap[V], ip []*smiterp[V], firstv bool) *smiter[V] {
	ir := &smiter[V]{w: w, ip: ip, firstv: firstv}
	return ir
}

func (ir *smiter[V]) IsValid() bool {
	if ir.ip != nil && len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *smiter[V]) Key() (k []string) {
	kb := []string{}
	for _, i := range ir.ip {
		kb = append(kb, i.qs.It[i.i].ek...)
	}
	return kb
}

func (ir *smiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *smiter[V]) Next() (b bool) {
	//small to large
	if ir == nil {
		return false
	}
	if ir.firstv {
		ir.firstv = false
		return true
	}
p0:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i >= 0 && ir.ip[len(ir.ip)-1].i < len(ir.ip[len(ir.ip)-1].qs.It) {
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i == nil {
		p1:
			if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i+1 < len(ir.ip[len(ir.ip)-1].qs.It) {
				ir.ip[len(ir.ip)-1].i += 1
				if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == false {
					if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
						qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
						if len(qs.It) > 0 {
							ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: 0})
							if ir.IsValid() {
								return true
							} else {
								goto p0
							}
						} else {
							ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
							goto p1
						}
					} else {
						goto p1
					}
				} else {
					return true
				}
			} else {
				if len(ir.ip)-1 < 0 {
					return false
				}
				ir.ip = ir.ip[:len(ir.ip)-1]
				goto p1
			}
		} else {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: 0})
				if ir.IsValid() {
					return true
				} else {
					goto p0
				}
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p0
			}
		}
	}
	return false
}

func (ir *smiter[V]) Prev() (b bool) {
	if ir == nil {
		return false
	}
	//large to small
	if ir.firstv {
		ir.firstv = false
		return true
	}
p1:
	if len(ir.ip)-1 >= 0 && ir.ip[len(ir.ip)-1].i-1 >= 0 {
		ir.ip[len(ir.ip)-1].i -= 1
	p2:
		if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
			qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
			if len(qs.It) > 0 {
				ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: len(qs.It) - 1})
				goto p2
			} else {
				ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
				goto p2
			}
		} else {
			if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv == true {
				return true
			} else {
				goto p1
			}
		}
	} else {
		if len(ir.ip)-1 < 0 {
			return false
		}
		ir.ip = ir.ip[:len(ir.ip)-1]
		if ir.IsValid() {
			return true
		}
		goto p1
	}
	return false
}

func (ir *smiter[V]) prevMax() (b bool) {
p2:
	if ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i != nil {
		qs := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
		if len(qs.It) > 0 {
			ir.ip = append(ir.ip, &smiterp[V]{qs: qs, i: len(qs.It) - 1})
			goto p2
		} else {
			ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i = nil
			goto p2
		}
	}
	if len(ir.ip) > 0 {
		ir.ip[len(ir.ip)-1].i += 1
	}
	return true
}

type smpiter[V any] struct {
	w  *smap[V]
	ip []*smiterp[V]
	ke []string
	bf bool
}

func newsmpiter[V any](w *smap[V], ke []string, ip []*smiterp[V]) *smpiter[V] {
	ir := &smpiter[V]{w: w, ke: ke, ip: ip}
	return ir
}

func (ir *smpiter[V]) IsValid() bool {
	if ir.ip != nil && ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].bv {
		return true
	}
	return false
}

func (ir *smpiter[V]) Key() (k []string) {
	kb := []string{}
	for _, i := range ir.ip {
		kb = append(kb, []string(i.qs.It[i.i].ek)...)
	}
	return kb
}

func (ir *smpiter[V]) Val() (v V) {
	return ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].v
}

func (ir *smpiter[V]) Next() (b bool) {
	if ir == nil || len(ir.ip)-1 < 0 {
		return false
	}
	if ir.bf == false {
		ir.bf = true
		if ir.IsValid() {
			return true
		}
	}
	cur := ir.ip[len(ir.ip)-1].qs.It[ir.ip[len(ir.ip)-1].i].i
	if cur == nil {
		return false
	}
	for len(ir.ke) > 0 {
		i := cur.Index(smitemfirstcmp[V], &smitem[V]{ek: []string{ir.ke[0]}})
		if i == -1 {
			return false
		} else {
			sn := smsamecnt(ir.ke, cur.It[i].ek)
			if sn == len(cur.It[i].ek) {
				if cur.It[i].bv {
					ir.ip = append(ir.ip, &smiterp[V]{qs: cur, i: i})
					ir.ke = ir.ke[sn:]
					return true
				} else {
					if cur.It[i].i != nil {
						ir.ip = append(ir.ip, &smiterp[V]{qs: cur, i: i})
						ir.ke = ir.ke[sn:]
						cur = cur.It[i].i
					} else {
						return false
					}
				}
			} else {
				return false
			}
		}
	}
	return false
}

//end of smap define

// read stdin multiple lines;
func StdinReadLineList() (lines []string) {
	var binblock, binb2 bool
	scanner := bufio.NewScanner(os.Stdin)
	prefix := ""
	for scanner.Scan() {
		st := scanner.Text()
		//fmt.Println(st)
		if binblock == false && strings.Trim(st, " \r\n\t") == "" {
			break
		}
		if binblock {
			lines[len(lines)-1] += st
		} else if binb2 {
			lines[len(lines)-1] += st
		} else {
			lines = append(lines, st)
		}

		for i := 0; i < len(st); i++ {
			if binb2 == false {
				if binblock == false && st[i] == '"' {
					binblock = true
				} else if st[i] == '\\' {
					i += 1
				} else if binblock == true && st[i] == '"' {
					binblock = false
				}
			}
			if binblock == false {
				if binb2 == false && st[i] == '`' {
					binb2 = true
				} else if st[i] == '\\' {
					i += 1
				} else if binb2 == true && st[i] == '`' {
					binb2 = false
				}
			}
		}
		prefix = ""
		for i := 0; i < len(st); i += 1 {
			if st[i] == '\t' {
				prefix += "\t"
			}
		}
		//前面空格或者Tab自动填充
		//robotgo.TypeStr(prefix)

	}
	return lines
}

// read stdin multiple lines;
func StdinReadLines() (linesstr string) {
	var lines []string
	var binblock, binb2 bool
	scanner := bufio.NewScanner(os.Stdin)
	prefix := ""
	for scanner.Scan() {
		st := scanner.Text()
		//fmt.Println(st)
		if binblock == false && strings.Trim(st, " \r\n\t") == "" {
			break
		}
		if binblock {
			lines[len(lines)-1] += st
		} else if binb2 {
			lines[len(lines)-1] += st
		} else {
			lines = append(lines, st)
		}

		for i := 0; i < len(st); i++ {
			if binb2 == false {
				if binblock == false && st[i] == '"' {
					binblock = true
				} else if st[i] == '\\' {
					i += 1
				} else if binblock == true && st[i] == '"' {
					binblock = false
				}
			}
			if binblock == false {
				if binb2 == false && st[i] == '`' {
					binb2 = true
				} else if st[i] == '\\' {
					i += 1
				} else if binb2 == true && st[i] == '`' {
					binb2 = false
				}
			}
		}
		prefix = ""
		for i := 0; i < len(st); i += 1 {
			if st[i] == '\t' {
				prefix += "\t"
			}
		}
		//前面空格或者Tab自动填充
		//robotgo.TypeStr(prefix)

	}
	return strings.Join(lines, "\n")
}

// console scan one line;
func StdinReadLine() (line string) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		st := scanner.Text()
		return st
	}
	return line
}

func cnt(lv any, fc any) (cnt int) {
	var v0 U1
	var f0 U1
	switch lv.(type) {
	case U1:
		v0 = lv.(U1)
	case s:
		v0 = U1(lv.(s))
	case rune:
		v0 = U1(s([]rune{lv.(rune)}))
	case byte:
		v0 = []byte{lv.(byte)}
	default:
		E("type error", tn(lv), lv)
	}
	switch fc.(type) {
	case U1:
		f0 = fc.(U1)
	case s:
		f0 = U1(fc.(s))
	case rune:
		f0 = U1(s([]rune{fc.(rune)}))
	case byte:
		f0 = []byte{fc.(byte)}
	default:
		E("type error", tn(fc), fc)
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			if v0[i] == f0[fi] {
				fi += 1
				if fi == len(f0) {
					cnt += 1
					fi = 0
				}
			}
		}
	}
	return cnt
}

// string has sub string
func has(lv any, fc any) (cnt bool) {
	var v0 U1
	var f0 U1
	switch lv.(type) {
	case U1:
		v0 = lv.(U1)
	case s:
		v0 = U1(lv.(s))
	case rune:
		v0 = U1(s([]rune{lv.(rune)}))
	case byte:
		v0 = []byte{lv.(byte)}
	default:
		E("type error", tn(lv), lv)
	}
	switch fc.(type) {
	case U1:
		f0 = fc.(U1)
	case s:
		f0 = U1(fc.(s))
	case rune:
		f0 = U1(s([]rune{fc.(rune)}))
	case byte:
		f0 = []byte{fc.(byte)}
	default:
		E("type error", tn(fc), fc)
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			switch absI(I(v0[i]) - I(f0[fi])) {
			case 0, 32:
				fi += 1
				if fi == len(f0) {
					return true
				}
			default:
				fi = 0
			}
		}
	}
	return false
}

// string or bytes prefix char or bytes or string count;
func pc(lv any, fc any) (cnt int) {
	var v0 U1
	var f0 U1
	switch lv.(type) {
	case U1:
		v0 = lv.(U1)
	case s:
		v0 = U1(lv.(s))
	case rune:
		v0 = U1(s([]rune{lv.(rune)}))
	case byte:
		v0 = []byte{lv.(byte)}
	default:
		E("type error", tn(lv), lv)
	}
	switch fc.(type) {
	case U1:
		f0 = fc.(U1)
	case s:
		f0 = U1(fc.(s))
	case rune:
		f0 = U1(s([]rune{fc.(rune)}))
	case byte:
		f0 = []byte{fc.(byte)}
	default:
		E("type error", tn(fc), fc)
	}

	fi := 0
	if len(f0) > 0 {
		for i := 0; i < len(v0); i += 1 {
			switch absI(I(v0[i]) - I(f0[fi])) {
			case 0, 32:
				fi += 1
				if fi == len(f0) {
					cnt += 1
					fi = 0
				}
			default:
				return cnt
			}
		}
	}
	return cnt
}

// ternary
func ter[T any](b bool, v1, v2 T) T {
	if b {
		return v1
	} else {
		return v2
	}
}

func repeat(a any, n int) (o []byte) {
	switch a.(type) {
	case byte:
		for i := 0; i < n; i += 1 {
			o = append(o, a.(byte))
		}
	case rune:
		rn := []rune{}
		for i := 0; i < n; i += 1 {
			rn = append(rn, a.(rune))
		}
		o = append(o, []byte(string(rn))...)
	case string:
		for i := 0; i < n; i += 1 {
			o = append(o, []byte(a.(string))...)
		}
	case []byte:
		for i := 0; i < n; i += 1 {
			o = append(o, a.([]byte)...)
		}
	case uint16:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case uint32:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>24), byte(a.(uint16)>>16), byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case uint64:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(uint16)>>56), byte(a.(uint16)>>48), byte(a.(uint16)>>40), byte(a.(uint16)>>32), byte(a.(uint16)>>24), byte(a.(uint16)>>16), byte(a.(uint16)>>8), byte(a.(uint16)>>0))
		}
	case int8:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int8)>>0))
		}
	case int16:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int16)>>8), byte(a.(int16)>>0))
		}
	case int64:
		for i := 0; i < n; i += 1 {
			o = append(o, byte(a.(int16)>>56), byte(a.(int16)>>48), byte(a.(int16)>>40), byte(a.(int16)>>32), byte(a.(int16)>>24), byte(a.(int16)>>16), byte(a.(int16)>>8), byte(a.(int16)>>0))
		}
	default:
		panic(reflect.TypeOf(a).String())
	}
	return o
}

// repeat any
func reas(v any, n int) s {
	return s(repeat(v, n))
}

// repeat blank string;
func rebk(n int) s {
	return s(repeat(' ', n))
}

// tab repeat as string;
func retab(n int) s {
	return s(repeat('\t', n))
}

// rebyte with count
func reuu(b byte, cnt int) (out []byte) {
	for i := 0; i < cnt; i += 1 {
		out = append(out, b)
	}
	return out
}

func reru(b rune, cnt int) (out []rune) {
	for i := 0; i < cnt; i += 1 {
		out = append(out, b)
	}
	return out
}

func reruz(b rune, cnt int) (out []byte) {
	rus := []rune{}
	for i := 0; i < cnt; i += 1 {
		rus = append(rus, b)
	}
	return U1(s(rus))
}

func rerus(b rune, cnt int) (out s) {
	rus := []rune{}
	for i := 0; i < cnt; i += 1 {
		rus = append(rus, b)
	}
	return s(rus)
}

// repeat newline=nl as string;
func renl(n int) s {
	return s(repeat('\t', n))
}

// repeat any return U1
func reaz(v any, n int) U1 {
	return U1(repeat(v, n))
}

/*
type Tree struct {
	name     string
	expr     string //表达式,数据,word phrase sentence typed_data;一般只有一个, 多个expr表示多个条件适用于children, 联系描述;
	note     string
	data     any
	children []*Tree //children;
	parent   *Tree
}

// '//'注解只能在行头,以便快速解析;
func TreeFromBytes(r []byte) (t *Tree, err error) {
	t = &Tree{}
	r = bytes.Trim(r, " \t\r\n")
	if len(r) == 0 {
		return NewTree("", "", nil, nil), nil
	}
	lis := ssp(s(r), "\n")
	oldtabcnt := 0
	curt := t
	curtchain := []*Tree{t}
	for i := 0; i < len(lis); i += 1 {
		tabcnt := pc(lis[i], "\t")
		expr := ""
		note := ""
		dpr("lis[i]", lis[i])
		if len(lis[i]) >= 2 && lis[i][tabcnt] == '/' && lis[i][tabcnt+1] == '/' {
			note = lis[i]
		} else {
			expr = lis[i]
		}
		//跳过""中string的"//"
		// for j := 0; j < len(lis[i]); j += 1 {
		// 	if lis[i][j] == '"' {
		// 		for ; j < len(lis[i]); j += 1 {
		// 			if lis[i][j] == '\\' {
		// 				if lis[i][j+1] == 'x' {
		// 					j += 2
		// 				} else {
		// 					j += 1
		// 				}
		// 			} else if lis[i][j] == '"' {
		// 				j += 1
		// 				break
		// 			}
		// 		}
		// 	} else if j+1 < len(lis[i]) && lis[i][j] == '/' && lis[i][j+1] == '/' {
		// 		expr = trr(s(lis[i][:j]), " \t\r\n")
		// 		note = s(lis[i][j+2:])
		// 		break
		// 	} else {

		// 	}
		// }
		if expr == "" && note == "" {
			if i+1 == len(lis) {
				dpr("continue")
				continue
			}
			expr = lis[i]
		}
		nt := &Tree{expr: expr, note: note}
		if tabcnt == oldtabcnt {
			nt.parent = curt
			curt.children = append(curt.children, nt)
		} else {
			if tabcnt > oldtabcnt {
				if len(curt.children) > 0 {
					curt = curt.children[len(curt.children)-1]
					nt.parent = curt
					curt.children = append(curt.children, nt)
					oldtabcnt = tabcnt
					curtchain = append(curtchain, curt)
				} else {
					oldtabcnt = tabcnt
					nt.parent = curt
					curt.children = append(curt.children, nt)
				}
			} else { //tabcnt < oldtabcnt
				offsetcnt := oldtabcnt - tabcnt
				if offsetcnt >= 1 && offsetcnt <= len(curtchain) {
					curtchain = curtchain[:tabcnt+1]
					curt = curtchain[len(curtchain)-1]
					nt.parent = curt
					curt.children = append(curt.children, nt)
					oldtabcnt = tabcnt
				} else {
					return nil, errors.New("tree document error")
				}
			}
		}
	}
	return t, nil
}

func TreeToBytes(t *Tree) (r []byte) {
	if t == nil {
		return r
	}
	if t.expr == "" && t.note == "" {
		return treeToBytes(t, -1)
	} else {
		return treeToBytes(t, 0)
	}
}

func treeToBytes(t *Tree, deep int) (b []byte) {
	if deep != -1 {
		b = zam(b, repeat('\t', deep), trs(t.expr), ty[s](len(t.note) == 0, "", "\t"), trs(t.note), "\n")
	}
	if len(t.children) == 0 {
		return b
	}
	for _, c := range t.children {
		b = zam(b, treeToBytes(c, deep+1))
	}
	return b
}

type Trees []*Tree

func NewTrees() (o Trees) {
	return Trees([]*Tree{})
}

func (ts Trees) N(na string) (o *Tree) {
	for _, ch := range ts {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (ts Trees) R(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range ts {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node parent
func (ts Trees) Parent() (o *Tree) {
	return ts[0].parent
}

// node index
func (ts Trees) I(i int) (o *Tree) {
	return ts[i]
}

// node first
func (ts Trees) First() (o *Tree) {
	return ts[0]
}

// node last
func (ts Trees) Last() (o *Tree) {
	return ts[len(ts)-1]
}

// size
func (ts Trees) Size() int {
	return len(ts)
}

// node root
func (ts Trees) Root() (o *Tree) {
	rt := ts[0].parent
	for rt.parent != nil {
		rt = rt.parent
	}
	return rt
}

// new tree
func NewTree(expr, note string, data any, children []*Tree) (o *Tree) {
	return &Tree{expr: expr, note: note, data: data, parent: nil, children: children}
}

// node expr
func (t *Tree) Expr() (expr string) {
	return t.expr
}

// node note
func (t *Tree) Note() (note string) {
	return t.note
}

// node data
func (t *Tree) Data() (data any) {
	return t.data
}

// node parent
func (t *Tree) Parent() (parent *Tree) {
	dpr(t)
	return t.parent
}

// node expr
func (t *Tree) SetExpr(expr string) (o *Tree) {
	t.expr = expr
	return t
}

// node note
func (t *Tree) SetNote(note string) (o *Tree) {
	t.note = note
	return t
}

// node data
func (t *Tree) SetData(data any) (o *Tree) {
	t.data = data
	return t
}

// node set parent
func (t *Tree) SetParent(parent *Tree) (o *Tree) {
	t.parent = parent
	return t
}

// node prepend child
func (t *Tree) ChildFrontAdd(v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children, v.(*Tree))
	case []any:
		va := v.([]any)
		if len(va) == 3 && tn(va[0]) == "string" && tn(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree]([]*Tree{ct}, t.children)
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node append child
func (t *Tree) ChildBackAdd(v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children, v.(*Tree))
	case []any:
		va := v.([]any)
		if len(va) == 3 && tn(va[0]) == "string" && tn(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree](t.children, ct)
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node children insert
func (t *Tree) ChildrenInsert(i int, v any) (o *Tree) {
	switch v.(type) {
	case *Tree:
		v.(*Tree).parent = t
		t.children = am[*Tree](t.children[:i], v.(*Tree), t.children[i:])
	case []any:
		va := v.([]any)
		if len(va) == 3 && tn(va[0]) == "string" && tn(va[1]) == "string" {
			expr := va[0].(string)
			note := va[1].(string)
			ct := &Tree{expr: expr, note: note, data: va[3], parent: t}
			t.children = am[*Tree](t.children[:i], ct, t.children[i:])
		} else {
			E("tree children insert parameter error")
		}
	default:
		E("tree children insert parameter error")
	}
	return t
}

// node children delete
func (t *Tree) ChildrenFrontDel(i int) (o *Tree) {
	t.children = t.children[1:]
	return t
}

// node children delete
func (t *Tree) ChildrenBackDel(i int) (o *Tree) {
	t.children = t.children[:len(t.children)-1]
	return t
}

// node children delete
func (t *Tree) ChildrenDel(i int) (o *Tree) {
	t.children = am[*Tree](t.children[:i], t.children[i+1:])
	return t
}

// node sibling first
func (t *Tree) SiblingFirst() (o *Tree) {
	return t.parent.children[0]
}

// node sibling last
func (t *Tree) SiblingLast() (o *Tree) {
	return t.parent.children[len(t.parent.children)-1]
}

// node by name
func (t *Tree) SiblingN(na string) (o *Tree) {
	for _, ch := range t.parent.children {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (t *Tree) SiblingR(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range t.parent.children {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node index
func (t *Tree) SiblingI(i int) (o *Tree) {
	return t.parent.children[i]
}

// node by name
func (t *Tree) ChildrenN(na string) (o *Tree) {
	for _, ch := range t.children {
		if ch.expr == na {
			return ch
		}
	}
	return o
}

// node by regex
func (t *Tree) ChildrenR(regex string) (o *Tree) {
	re, ree := regexp.Compile(regex)
	if ree == nil {
		for _, ch := range t.children {
			if re.MatchString(ch.expr) {
				return ch
			}
		}
	}
	return o
}

// node index
func (t *Tree) ChildrenI(i int) (o *Tree) {
	return t.children[i]
}

// node children append
func (t *Tree) ChildrenAppend(ch *Tree) (o *Tree) {
	t.children = append(t.children, ch)
	return t
}

// node parent append
func (t *Tree) ParentAppend(ch *Tree) (o *Tree) {
	t.parent.children = append(t.parent.children, ch)
	return t
}

// sibling prev
func (t *Tree) Prev() (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				return t.parent.children[i-1]
			}
		}
	}
	return o
}

// sibling next
func (t *Tree) Next() (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i+1 < len(t.parent.children) {
				return t.parent.children[i-1]
			}
		}
	}
	return o
}

// node siblie insert befor
func (t *Tree) SiblingInsertBefor(v *Tree) (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				v.parent = t.parent
				t.parent.children = am[*Tree](t.parent.children[:i], v, t.parent.children[i:])
				return v
			}
		}
	}
	return o
}

// node siblie insert after
func (t *Tree) SiblingInsertAfter(v *Tree) (o *Tree) {
	for i, ch := range t.parent.children {
		if ch == t {
			if i-1 >= 0 {
				v.parent = t.parent
				t.parent.children = am[*Tree](t.parent.children[:i+1], v, t.parent.children[i+1:])
				return v
			}
		}
	}
	return o
}

// node sibling insert at
func (t *Tree) SiblingInsert(i int, v *Tree) (o *Tree) {
	v.parent = t.parent
	t.parent.children = am[*Tree](t.parent.children[:i+1], v, t.parent.children[i+1:])
	return v
}

// node sibling length
func (t *Tree) SiblingLength() (i int) {
	return len(t.parent.children)
}

// node move to parent
func (t *Tree) MoveToParent() (o *Tree) {
	t = t.parent
	return t
}

// node children
func (t *Tree) Children() (o Trees) {
	return Trees(t.children)
}

// node set children
func (t *Tree) SetChildren(ts Trees) (o *Tree) {
	t.children = []*Tree(ts)
	return t
}

// node children first
func (t *Tree) ChildrenFirst() (o *Tree) {
	if len(t.children) > 0 {
		return t.children[0]
	}
	return nil
}

// node children last
func (t *Tree) ChildrenLast() (o *Tree) {
	if len(t.children) > 0 {
		return t.children[len(t.children)-1]
	}
	return nil
}

// node parent children
func (t *Tree) ParentChildren() (o Trees) {
	return Trees(t.parent.children)
}

// node root
func (t *Tree) Root() (o *Tree) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
	}
	return rt
}

// node move to root
func (t *Tree) MoveToRoot() (o *Tree) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
	}
	t = rt
	return rt
}

// node path
func (t *Tree) Path(sep string) (o string) {
	rt := t
	o += trs(t.expr) + ty[s](len(t.note) == 0, "", "\t") + trs(t.note)
	for rt.parent != nil {
		rt = rt.parent
		o += sep + trs(t.expr) + ty[s](len(t.note) == 0, "", "\t") + trs(t.note)
	}
	return o
}

// node path chain
func (t *Tree) PathNodes() (o []*Tree) {
	rt := t
	o = append(o, rt)
	for rt.parent != nil {
		rt = rt.parent
		o = append(o, rt)
	}
	return o
}

// node path length
func (t *Tree) PathLen() (o int) {
	rt := t
	for rt.parent != nil {
		rt = rt.parent
		o += 1
	}
	return o
}

// node path
func (t *Tree) NodeGet(path, sep string) (o *Tree) {
	pathls := ssp(path, sep)
	var bprefixslash bool
	var curt *Tree
	if spref(path, sep) {
		bprefixslash = true
		curt = t.Root()
	} else {
		curt = t
	}
	cdirls := t.PathNodes()
	if len(cdirls) > 0 {
		cdirls = cdirls[:len(cdirls)-1]
	}
	if spref(path, sep) {
		if len(cdirls) > 0 {
			cdirls = cdirls[:1]
		}
	}
	for i := 0; i < len(pathls); i++ {
		if pathls[i] == "." || pathls[i] == "" {
			if bprefixslash && len(cdirls) == 0 {
				//cdirls = append(cdirls, "")
			}
		} else if pathls[i] == ".." {
			if len(pathls)-1 >= 0 {
				curt = curt.parent
				cdirls = cdirls[:len(cdirls)-1]
			}
		} else {
			pin := curt.ChildrenN(pathls[i])
			cdirls = append(cdirls, pin)
		}
	}
	return cdirls[len(cdirls)-1]
}

// xpath
var _ xpath.NodeNavigator = &TreeNodeNavigator{}

// TreeDisableSelectorCache will disable caching for the query selector if value is true.
var TreeDisableSelectorCache = false

// TreeSelectorCacheMaxEntries allows how many selector object can be caching. Default is 50.
// Will disable caching if TreeSelectorCacheMaxEntries <= 0.
var TreeSelectorCacheMaxEntries = 1000

var (
	TreeCacheOnce  sync.Once
	TreeCache      *lru.Cache
	TreeCacheMutex sync.Mutex
)

func getQuery(expr string) (*xpath.Expr, error) {
	if TreeDisableSelectorCache || TreeSelectorCacheMaxEntries <= 0 {
		return xpath.Compile(expr)
	}
	TreeCacheOnce.Do(func() {
		TreeCache = lru.New(TreeSelectorCacheMaxEntries)
	})
	TreeCacheMutex.Lock()
	defer TreeCacheMutex.Unlock()
	if v, ok := TreeCache.Get(expr); ok {
		return v.(*xpath.Expr), nil
	}
	v, err := xpath.Compile(expr)
	if err != nil {
		return nil, err
	}
	TreeCache.Add(expr, v)
	return v, nil

}

// TreeCreateXPathNavigator creates a new xpath.TreeNodeNavigator for the specified html.Tree.
func TreeCreateXPathNavigator(top *Tree) *TreeNodeNavigator {
	return &TreeNodeNavigator{cur: top, root: top}
}

// Find is like QueryAll but will panics if `expr` cannot be parsed.
func TreeFind(top *Tree, expr string) []*Tree {
	nodes, err := TreeQueryAll(top, expr)
	if err != nil {
		panic(err)
	}
	return nodes
}

// FindOne is like Query but will panics if `expr` cannot be parsed.
func TreeFindOne(top *Tree, expr string) *Tree {
	node, err := TreeQuery(top, expr)
	if err != nil {
		panic(err)
	}
	return node
}

// QueryAll searches the Tree that matches by the specified XPath expr.
// Return an error if the expression `expr` cannot be parsed.
func TreeQueryAll(top *Tree, expr string) ([]*Tree, error) {
	exp, err := getQuery(expr)
	if err != nil {
		return nil, err
	}
	return TreeQuerySelectorAll(top, exp), nil
}

// Query searches the Tree that matches by the specified XPath expr,
// and returns first element of matched.
func TreeQuery(top *Tree, expr string) (*Tree, error) {
	exp, err := getQuery(expr)
	if err != nil {
		return nil, err
	}
	return TreeQuerySelector(top, exp), nil
}

// QuerySelectorAll searches all of the Tree that matches the specified XPath selectors.
func TreeQuerySelectorAll(top *Tree, selector *xpath.Expr) []*Tree {
	t := selector.Select(TreeCreateXPathNavigator(top))
	var elems []*Tree
	for t.MoveNext() {
		elems = append(elems, (t.Current().(*TreeNodeNavigator)).cur)
	}
	return elems
}

// QuerySelector returns the first matched XML Tree by the specified XPath selector.
func TreeQuerySelector(top *Tree, selector *xpath.Expr) *Tree {
	t := selector.Select(TreeCreateXPathNavigator(top))
	if t.MoveNext() {
		return (t.Current().(*TreeNodeNavigator)).cur
	}
	return nil
}

// TreeNodeNavigator is for navigating JSON document.
type TreeNodeNavigator struct {
	root, cur *Tree
	attri     int
}

func (a *TreeNodeNavigator) Current() *Tree {
	return a.cur
}

func (a *TreeNodeNavigator) NodeType() xpath.NodeType {
	if a.cur.parent == nil {
		return xpath.RootNode
	} else if len(a.cur.children) == 0 {
		return xpath.TextNode
	} else {
		return xpath.ElementNode
	}
}

func (a *TreeNodeNavigator) LocalName() string {
	if a.attri != -1 {
		return a.cur.data.([]string)[a.attri*2]
	}
	return ""
}

func (a *TreeNodeNavigator) Prefix() string {
	return ""
}

func (a *TreeNodeNavigator) Value() string {
	if a.attri != -1 {
		return a.cur.data.([]string)[a.attri*2+1]
	}
	return trs(a.cur.expr) + ty[s](len(a.cur.note) == 0, "", "\t") + trs(a.cur.note)
}

func (a *TreeNodeNavigator) GetValue() interface{} {
	return a.cur.expr
}

func (a *TreeNodeNavigator) Copy() xpath.NodeNavigator {
	n := *a
	return &n
}

func (a *TreeNodeNavigator) MoveToRoot() {
	a.cur = a.root
}

func (a *TreeNodeNavigator) MoveToParent() bool {

	if n := a.cur.parent; n != nil {
		a.cur = n
		if a.attri != -1 {
			a.attri = -1
		}
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToNextAttribute() bool {
	switch a.cur.data.(type) {
	case []string:
		if a.attri+1 < len(a.cur.data.([]string))/2 {
			a.attri += 1
			return true
		}
	}
	return false
}

func (a *TreeNodeNavigator) MoveToChild() bool {
	if a.attri != -1 {
		return false
	}
	if len(a.cur.children) > 0 {
		a.cur = a.cur.children[0]
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToFirst() bool {
	if a.attri != -1 || a.cur == a.cur.SiblingFirst() {
		return false
	}
	a.cur = a.cur.parent.children[0]
	return true
}

func (a *TreeNodeNavigator) String() string {
	return a.Value()
}

func (a *TreeNodeNavigator) MoveToNext() bool {
	if a.attri != -1 {
		return false
	}
	if n := a.cur.Next(); n != nil {
		a.cur = n
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveToPrevious() bool {
	if a.attri != -1 {
		return false
	}
	if n := a.cur.Prev(); n != nil {
		a.cur = n
		return true
	}
	return false
}

func (a *TreeNodeNavigator) MoveTo(other xpath.NodeNavigator) bool {
	node, ok := other.(*TreeNodeNavigator)
	if !ok || node.root != a.root {
		return false
	}
	a.cur = node.cur
	a.attri = node.attri
	return true
}

// tree size
func (t *Tree) ChildrenLength() int {
	return len(t.children)
}
*/

// now
func now() time.Time {
	return time.Now()
}
func nownano() int64 {
	return time.Now().UnixNano()
}
func nowmsec() int64 {
	return time.Now().UnixNano() / 1000
}
func nowMsec() int64 {
	return time.Now().UnixNano() / 1000000
}
func nowsec() int64 {
	return time.Now().Unix()
}
func now3339nano() (st string) {
	return time.Now().Format(time.RFC3339Nano)
}
func now3339() (st string) {
	return time.Now().Format(time.RFC3339)
}

// now time to file name time
func nowfnt() string {
	return time.Now().Format("20060102T150405999999999")
}

func nowfntmsec() string {
	return time.Now().Format("20060102T150405999999")
}

func nowfntMsec() string {
	return time.Now().Format("20060102T150405999")
}

func nowfntsec() string {
	return time.Now().Format("20060102T150405")
}

func tfnt(t time.Time) string {
	return t.Format("20060102T150405999999999")
}

func tfntmsec(t time.Time) string {
	return t.Format("20060102T150405999999")
}

func tfntMsec(t time.Time) string {
	return t.Format("20060102T150405999")
}

func tfntsec(t time.Time) string {
	return t.Format("20060102T150405")
}

func fnt(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405999999999", st, time.Local)
	return tm
}

func fntmsec(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405999999", st, time.Local)
	return tm
}

func fntMsec(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405999", st, time.Local)
	return tm
}

func fntsec(st string) time.Time {
	tm, _ := time.ParseInLocation("20060102T150405", st, time.Local)
	return tm
}

// file name date
func fnd() string {
	return time.Now().Format("20060102")
}

// file name date time
func fndt() string {
	return time.Now().Format("20060102T150405")
}

// file name date millisecond time
func fndmt() string {
	return time.Now().Format("20060102T150405999")
}

// file name date microsecond time
func fndMt() string {
	return time.Now().Format("20060102T150405999999")
}

// file name date microsecond time
func fndnt() string {
	return time.Now().Format("20060102T150405999999999")
}

// now time to iso time
func nowiso() string {
	return time.Now().Format("2006-01-02T15:04:05.999999999")
}

func nowisomsec() string {
	return time.Now().Format("2006-01-02T15:04:05.999999")
}

func nowisoMsec() string {
	return time.Now().Format("2006-01-02T15:04:05.999")
}

func nowisosec() string {
	return time.Now().Format("2006-01-02T15:04:05")
}

// time to iso time
func tiso(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999999999")
}

func tisomsec(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999999")
}

func tisoMsec(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.999")
}

func tisosec(t time.Time) string {
	return t.Format("2006-01-02T15:04:05")
}

func isot(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05.999999999", st, time.Local)
	return tm
}

func isomsect(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05.999999", st, time.Local)
	return tm
}

func isoMsect(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05.999", st, time.Local)
	return tm
}

func isosect(st string) time.Time {
	tm, _ := time.ParseInLocation("2006-01-02T15:04:05", st, time.Local)
	return tm
}

func rfc3339nanot(st string) (t1 time.Time) {
	t, _ := time.ParseInLocation(time.RFC3339Nano, st, time.Local)
	return t
}

func rfc3339t(st string) (t1 time.Time) {
	t, _ := time.ParseInLocation(time.RFC3339, st, time.Local)
	return t
}

func nanot(v int64) time.Time {
	return time.Unix(0, v)
}

func Msect(v int64) time.Time {
	return time.Unix(0, v*1000)
}

func msect(v int64) time.Time {
	return time.Unix(0, v*1000000)
}

func sect(v int64) time.Time {
	return time.Unix(v, 0)
}

func nanofnt(v int64) string {
	return time.Unix(0, v).Format("20060102T150405999999999")
}

func Msecfnt(v int64) string {
	return time.Unix(0, v*1000).Format("20060102T150405999999999")
}

func msecfnt(v int64) string {
	return time.Unix(0, v*1000000).Format("20060102T150405999999999")
}

func secfnt(v int64) string {
	return time.Unix(v, 0).Format("20060102T150405999999999")
}

func nanofntsec(v int64) string {
	return time.Unix(0, v).Format("20060102T150405")
}

func Msecfntsec(v int64) string {
	return time.Unix(0, v*1000).Format("20060102T150405")
}

func msecfntsec(v int64) string {
	return time.Unix(0, v*1000000).Format("20060102T150405")
}

func secfntsec(v int64) string {
	return time.Unix(v, 0).Format("20060102T150405")
}

func nanoiso(v int64) string {
	return time.Unix(0, v).Format("2006-01-02T15:04:05.999999999")
}

func Mseciso(v int64) string {
	return time.Unix(0, v*1000).Format("2006-01-02T15:04:05.999999999")
}

func mseciso(v int64) string {
	return time.Unix(0, v*1000000).Format("2006-01-02T15:04:05.999999999")
}

func seciso(v int64) string {
	return time.Unix(v, 0).Format("2006-01-02T15:04:05.999999999")
}

func nanoisosec(v int64) string {
	return time.Unix(0, v).Format("2006-01-02T15:04:05")
}

func Msecisosec(v int64) string {
	return time.Unix(0, v*1000).Format("2006-01-02T15:04:05")
}

func msecisosec(v int64) string {
	return time.Unix(0, v*1000000).Format("2006-01-02T15:04:05")
}

func secisosec(v int64) string {
	return time.Unix(v, 0).Format("2006-01-02T15:04:05")
}

func nano3339nano(v int64) string {
	return time.Unix(0, v).Format(time.RFC3339Nano)
}

func Msec3339nano(v int64) string {
	return time.Unix(0, v*1000).Format(time.RFC3339Nano)
}

func msec3339nanot(v int64) string {
	return time.Unix(0, v*1000000).Format(time.RFC3339Nano)
}

func sec3339nano(v int64) string {
	return time.Unix(v, 0).Format(time.RFC3339Nano)
}

func nano3339(v int64) string {
	return time.Unix(0, v).Format(time.RFC3339)
}

func Msec3339(v int64) string {
	return time.Unix(0, v*1000).Format(time.RFC3339)
}

func msec3339(v int64) string {
	return time.Unix(0, v*1000000).Format(time.RFC3339)
}

func sec3339(v int64) string {
	return time.Unix(v, 0).Format(time.RFC3339)
}

func tnano(t time.Time) int64 {
	return t.UnixNano()
}

func tMsec(t time.Time) int64 {
	return t.Unix()*1000000 + i8(t.Nanosecond())/1000
}

func tmsec(t time.Time) int64 {
	return t.Unix()*1000 + i8(t.Nanosecond())/1000000
}

func tsec(t time.Time) int64 {
	return t.Unix()
}

// path mod time
func pamt(path s) (modtm time.Time) {
	st, ste := os.Stat(path)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// file path mod time
func fimt(path s) (modtm time.Time) {
	st, ste := os.Stat(path)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// dir mod time
func dimt(path s) (modtm time.Time) {
	st, ste := os.Stat(path)
	if ste == nil {
		return st.ModTime()
	}
	return modtm
}

// string to time.Duration=dur;
func sdur(v string) (uv time.Duration) {
	i := 0
	if v[0] == '-' {
		i += 1
	}
	for _, c := range v {
		if c >= '0' && c <= '9' {
			i += 1
		} else {
			break
		}
	}
	uv2, _ := strconv.ParseInt(s(v[:i]), 10, 64)
	return time.Duration(uv2)
}

// dir max mod time
func dimtmax(dir s, mtmaxs ...time.Time) (mt time.Time) {
	st, ste := os.Stat(dir)
	if ste == nil {
		if len(mtmaxs) > 0 {
			mtmaxs[0] = st.ModTime()
		} else {
			if st.ModTime().After(mtmaxs[0]) {
				mtmaxs = append(mtmaxs, st.ModTime())
			}
		}
	}
	subs, _ := os.ReadDir(dir)
	for _, di := range subs {
		if di.IsDir() {
			dimtmax(dir+"/"+di.Name(), mtmaxs...)
		} else {
			st, ste := os.Stat(dir + "/" + di.Name())
			if ste == nil {
				if len(mtmaxs) > 0 {
					mtmaxs[0] = st.ModTime()
				} else {
					if st.ModTime().After(mtmaxs[0]) {
						mtmaxs = append(mtmaxs, st.ModTime())
					}
				}
			}
		}
	}
	return mtmaxs[0]
}

// string to time
func st(v s) (tm time.Time) {
	if len(v) == len("20060102T150405999999999") {
		tm, _ = time.ParseInLocation("20060102T150405999999999", v, time.Local)
	}
	if len(v) == len("20060102T150405999999") {
		tm, _ = time.ParseInLocation("20060102T150405999999", v, time.Local)
	}
	if len(v) == len("20060102T150405999") {
		tm, _ = time.ParseInLocation("20060102T150405999", v, time.Local)
	}
	if len(v) == len("20060102T150405") {
		tm, _ = time.ParseInLocation("20060102T150405", v, time.Local)
	}
	if len(v) == len("D20060102T150405999999999") {
		tm, _ = time.ParseInLocation("D20060102T150405999999999", v, time.Local)
	}
	if len(v) == len("D20060102T150405999999") {
		tm, _ = time.ParseInLocation("D20060102T150405999999", v, time.Local)
	}
	if len(v) == len("D20060102T150405999") {
		tm, _ = time.ParseInLocation("D20060102T150405999", v, time.Local)
	}
	if len(v) == len("D20060102T150405") {
		tm, _ = time.ParseInLocation("D20060102T150405", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999999999") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999999999", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999999") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999999", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05.999999999Z07:00") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05.999999999Z07:00", v, time.Local)
	}
	if len(v) == len("2006-01-02T15:04:05Z07:00") {
		tm, _ = time.ParseInLocation("2006-01-02T15:04:05Z07:00", v, time.Local)
	}
	return tm
}

// return nano second
func tsub(t time.Time, a any) int64 {
	switch v := a.(type) {
	case time.Time:
		return t.UnixNano() - v.UnixNano()
	case time.Duration:
		return t.Add(-v).UnixNano()
	default:
		return t.UnixNano() - ad(a)
	}
}

// return nano second
func tadd(t time.Time, a any) int64 {
	switch v := a.(type) {
	case time.Time:
		return t.UnixNano() + v.UnixNano()
	case time.Duration:
		return t.Add(v).UnixNano()
	default:
		return t.UnixNano() + ad(a)
	}
}

// time zero
func tmzero() time.Time {
	return time.Unix(0, 0)
}

// time max;
func tmmax() time.Time {
	return time.Unix(math.MaxInt64/2, 0)
}

// string parse time;
func spt(s string) (t time.Time) {
	if si(s, " ") == -1 && si(s, "T") == -1 {
		if len(s) == 5 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 8 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if si(s, ":") == -1 {
			if si(s, ".") == -1 {
				return time.Date(0, 0, 0, 0, 0, sI(s), 0, nil)
			} else {
				ls := ssp(s, ".")
				for i := len(ls[1]); i < 9; i += 1 {
					ls[1] += "0"
				}
				return time.Date(0, 0, 0, 0, 0, sI(ls[0]), sI(ls[1]), nil)
			}
		} else {
			min := sfs(s, ":")
			s = s[len(min)+1:]
			if si(s, ".") == -1 {
				return time.Date(0, 0, 0, 0, sI(min), sI(s), 0, nil)
			} else {
				ls := ssp(s, ".")
				for i := len(ls[1]); i < 9; i += 1 {
					ls[1] += "0"
				}
				return time.Date(0, 0, 0, 0, sI(min), sI(ls[0]), sI(ls[1]), nil)
			}
		}
	} else if si(s, "/") == -1 {
		if len(s) == 19 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006-01-02T15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 19 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006-01-02T15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006-01-02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006-01-02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if si(s, ".") != -1 && si(s, "Z") == -1 {
			if len(s)-si(s, ".") <= 9 {
				for i := len(s) - si(s, "."); i < 9; i += 1 {
					s += "0"
				}
				t0, te := time.ParseInLocation("2006-01-02T15:04:05.999999999", s, time.Local)
				if te == nil {
					return t0
				}
			}
		}
	} else {
		if len(s) == 19 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006/01/02T15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 19 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006/01/02 15:04:05", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006/01/02T15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 16 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006/01/02 15:04", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, "T") != -1 {
			t0, te := time.ParseInLocation("2006/01/02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if len(s) == 10 && si(s, " ") != -1 {
			t0, te := time.ParseInLocation("2006/01/02", s, time.Local)
			if te == nil {
				return t0
			}
		}
		if si(s, ".") != -1 && si(s, "Z") == -1 {
			if len(s)-si(s, ".") <= 9 {
				for i := len(s) - si(s, "."); i < 9; i += 1 {
					s += "0"
				}
				t0, te := time.ParseInLocation("2006/01/02T15:04:05.999999999", s, time.Local)
				if te == nil {
					return t0
				}
			}
		}
	}
	t0, te := time.Parse(time.RFC3339, s)
	if te == nil {
		return t0
	}
	t0, te = time.Parse(time.RFC3339Nano, s)
	if te == nil {
		return t0
	}
	ds := regexp.MustCompile("(02) (Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) (2006) (15):(04):(05)").FindAllStringSubmatch(s, 1)
	if len(ds) > 0 {
		return time.Date(sI(ds[0][3]), time.Month(monI(ds[0][2])), sI(ds[0][1]), sI(ds[0][4]), sI(ds[0][5]), sI(ds[0][6]), 0, nil)
	}
	return t
}

// string funcs
func s1clo(s1 []s) (r []s) {
	for _, v := range s1 {
		r = append(r, v)
	}
	return r
}

func si(sv, fv s) int {
	return strings.Index(sv, fv)
}

// string last index any;
func sli(sv, fv s) int {
	return strings.LastIndex(sv, fv)
}

func sia(sv, fv s) int {
	return strings.IndexAny(sv, fv)
}

func slia(sv, fv s) int {
	return strings.LastIndexAny(sv, fv)
}

// string enquote
func senq(src string) (str string) {
	p := 0
	zv := []byte{'"'}
	for p < len(src) {
		switch src[p] {
		case '\\':
			zv = append(zv, U1{'\\', '\\'}...)
			p += 1
		case '"':
			zv = append(zv, U1{'\\', '"'}...)
			p += 1
		default:
			zv = append(zv, src[p])
			p += 1
		}
	}
	zv = append(zv, '"')
	return string(zv)
}

// string dequote
func sdeq(src string) (str string) {
	if len(src) >= 2 && src[0] == '"' && src[len(src)-1] == '"' {
		p := 1
		src = src[:len(src)-1]
		zv := []byte{}
		for p < len(src) {
			switch src[p] {
			case '\\':
				p += 1
				switch src[p] {
				case 'x':
					zv = append(zv, byte(hI(src[p+1:p+3])))
					p += 3
				case 'u':
					zv = append(zv, U1(s([]rune{rune(hI(src[p+1 : p+9]))}))...)
					p += 9
				case 't':
					zv = append(zv, '\t')
					p += 1
				case 'r':
					zv = append(zv, '\r')
					p += 1
				case 'n':
					zv = append(zv, '\n')
					p += 1
				case '\'':
					zv = append(zv, '\'')
					p += 1
				case '"':
					zv = append(zv, '"')
					p += 1
				case '\\':
					zv = append(zv, '\\')
					p += 1
				default:
					//return nil, errors.New("unescape error at:" + Is(p))
					zv = append(zv, '\\')
					zv = append(zv, src[p])
					p += 1
				}
			default:
				zv = append(zv, src[p])
				p += 1
			}
		}
		return string(zv)
	} else {
		return src
	}
}

// string take front;
func stf(sv, fv s) s {
	i := strings.Index(sv, fv)
	if i != -1 {
		return sv[:i]
	}
	return sv
}

// string take from back;
func stb(sv, fv s) s {
	i := strings.LastIndex(sv, fv)
	if i != -1 {
		return sv[i+len(fv):]
	}
	return sv
}

// string take from n;
func stn(sv, fv s, n int) s {
	lis := ssp(sv, fv)
	if n >= 0 && n < len(lis) {
		return lis[n]
	}
	return ""
}

func StringsSameCnt(strs ...string) int {
	i := 0
	for ; i < len(strs[0]); i += 1 {
		ch := strs[0][i]
		for n := 1; n < len(strs); n += 1 {
			if i >= len(strs[n]) || strs[n][i] != ch {
				goto end
			}
		}
	}
end:
	return i
}

func strs(v any) s {
	switch e := v.(type) {
	case string:
		return strings.Trim(e, " \r\n\t")
	case []byte:
		return strings.Trim(s(e), " \r\n\t")
	default:
		E("strs type error", tn(v), v)
	}
	return ""
}

// 支持a-zA-Z0-9产生字符串,有'-'时两边不能左小右大;
func RangeStrGen(t string) string {
	tz := []byte{}
	for i := 0; i < len(t); i += 1 {
		if t[i] == '-' && i-1 >= 0 && i+1 < len(t) {
			for j := t[i-1]; j < t[i+1]; j += 1 {
				tz = append(tz, byte(j))
			}
		} else {
			tz = append(tz, t[i])
		}
	}
	return string(tz)
}

// trim string;有'-'时两边不能左小右大;
func str(in any, t s) s {
	tz := RangeStrGen(t)
	switch v := in.(type) {
	case U1:
		return strings.Trim(s(v), s(tz))
	case s:
		return strings.Trim(v, s(tz))
	default:
		return strings.Trim(fm("%v", in), s(tz))
	}
}
func strl(v, t s) s {
	t = RangeStrGen(t)
	return strings.TrimLeft(v, t)
}

func strr(v, t s) s {
	t = RangeStrGen(t)
	return strings.TrimRight(v, t)
}

// func ssp(sv, fv s) []s {
// 	return strings.Split(sv, fv)
// }

// string split=sp regex
func ssprx(v, rss s) []s {
	re, e := regexp.Compile(rss)
	if e == nil {
		rl := re.Split(v, -1)
		return rl
	}
	return nil
}

// string replace by regexp expression;#1 is match 1
func srex(v s, rss, rep s, n int) s {
	return s(zrex(U1(v), rss, rep, n))
}

// string regexp replace find all and replace
func srexi(v s, rss *regexp.Regexp, rep s, n int) s {
	return s(zrexi(U1(v), rss, rep, n))
}

// string regex full match replace
func srexf(v s, regex, rep s) s {
	return s(zrexf(U1(v), regex, rep))
}

// string regex full match replace
func srexfi(v s, regex *regexp.Regexp, rep s) s {
	return s(zrexfi(U1(v), regex, rep))
}

func srm(v, rss s) bool {
	re, e := regexp.Compile(rss)
	if e == nil {
		return re.MatchString(v)
	}
	return false
}

// string has prefix
func shp(v, pre s) bool {
	return strings.HasPrefix(v, pre)
}

// string has suffix
func shs(v, pre s) bool {
	return strings.HasSuffix(v, pre)
}

func scnt(sv, fv s) int {
	return scnt(sv, fv)
}

func sjoin(v []s, sep s) (r s) {
	return strings.Join(v, sep)
}

func sz(src any) U1 {
	switch srcv := src.(type) {
	case []byte:
		return srcv
	case []rune:
		return U1(s(srcv))
	case string:
		return U1(srcv)
	default:
		E("不支持类型:", tn(src), src)
	}
	return nil
}

func ssor(ss []s) {
	sort.Strings(ss)
}

func zi(sv U1, fv any) int {
	switch av := fv.(type) {
	case string:
		return bytes.Index(sv, U1(av))
	case []byte:
		return bytes.Index(sv, av)
	case byte:
		return bytes.Index(sv, []byte{av})
	case rune:
		return bytes.Index(sv, U1(s([]rune{av})))
	default:
		E("bytes index type error", tn(av), av)
	}
	return -1
}

func zli(zv U1, fv any) int {
	switch av := fv.(type) {
	case string:
		return bytes.LastIndex(zv, U1(av))
	case []byte:
		return bytes.LastIndex(zv, av)
	case byte:
		return bytes.LastIndex(zv, []byte{av})
	case rune:
		return bytes.LastIndex(zv, U1(s([]rune{av})))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

// bytes to lower
func zlo(va []byte) (out U1) {
	for i := 0; i < len(va); i += 1 {
		if va[i] >= 'A' && va[i] <= 'Z' {
			va[i] = va[i] + 32
		}
	}
	return va
}

// bytes to upper
func zup(va []byte) (out U1) {
	for i := 0; i < len(va); i += 1 {
		if va[i] >= 'a' && va[i] <= 'z' {
			va[i] = va[i] - 32
		}
	}
	return va
}

// bytes has prefix
func zpre(va, pre []byte) bool {
	return bytes.HasPrefix(va, pre)
}

// bytes has suffix
func zsuf(va, pre []byte) bool {
	return bytes.HasSuffix(va, pre)
}

// bytes has prefix string
func zpres(va U1, pre s) bool {
	return bytes.HasPrefix(va, []byte(pre))
}

// string prefix within []string;
func zpress(s0 U1, sfs []s) string {
	for _, sf := range sfs {
		if bytes.HasPrefix(s0, U1(sf)) {
			return sf
		}
	}
	return ""
}

// bytes has suffix string
func zsufs(va U1, pre s) bool {
	return bytes.HasSuffix(va, U1(pre))
}

// bytes has prefix insensitive
func zprei(va, pre []byte) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			rl := int16(va[i]) - int16(pre[i])
			if !(rl == 0 || rl == 32 || rl == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

// bytes has suffix insensitive
func zsufi(va, pre []byte) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			rl := int16(va[len(va)-len(pre)+i]) - int16(pre[i])
			if !(rl == 0 || rl == 32 || rl == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func zcmpi(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i += 1 {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// bytes has prefix insensitive
func zpresi(va []byte, pre string) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			rl := int16(va[i]) - int16(pre[i])
			if !(rl == 0 || rl == 32 || rl == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

// bytes has suffix insensitive
func zsufsi(va []byte, pre s) bool {
	for i := 0; i < len(pre); i += 1 {
		if i < len(va) {
			rl := int16(va[len(va)-len(pre)+i]) - int16(pre[i])
			if !(rl == 0 || rl == 32 || rl == -32) {
				return false
			}
		} else {
			return false
		}
	}
	return true
}

func zia(v U1, fc any) int {
	switch fv := fc.(type) {
	case string:
		return bytes.IndexAny(v, fv)
	case []byte:
		return bytes.IndexAny(v, s(fv))
	case byte:
		return bytes.IndexAny(v, s([]byte{fv}))
	case rune:
		return bytes.IndexAny(v, s([]rune{fv}))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

func zlia(v U1, fc any) int {
	switch fv := fc.(type) {
	case string:
		return bytes.LastIndexAny(v, fv)
	case []byte:
		return bytes.LastIndexAny(v, s(fv))
	case byte:
		return bytes.LastIndexAny(v, s([]byte{fv}))
	case rune:
		return bytes.LastIndexAny(v, s([]rune{fv}))
	default:
		E("bytes index type error", tn(fv), fv)
	}
	return -1
}

func ztrs(v U1) U1 {
	return bytes.Trim(v, " \r\n\t")
}

func ztr(v U1, t s) U1 {
	return bytes.Trim(v, t)
}

func ztrl(v U1, t s) U1 {
	return bytes.TrimLeft(v, t)
}

func ztrr(v U1, t s) U1 {
	return bytes.TrimRight(v, t)
}

//	func zsp(v U1, fc U1) []U1 {
//		return bytes.Split(v, fc)
//	}
func ZSP(s0 U1, sep s) []U1 {
	return bytes.Split(s0, U1(sep))
}

func zspn(s0 U1, sep s, n int) []U1 {
	return bytes.SplitN(s0, U1(sep), n)
}

// bytes regex split all;
func zsprx(v U1, rss s) []s {
	re, e := regexp.Compile(s(rss))
	if e == nil {
		return re.Split(s(v), -1)
	}
	return nil
}

// bytes regex split n;
func zsprxn(v U1, rss s, n int) []s {
	re, e := regexp.Compile(s(rss))
	if e == nil {
		return re.Split(s(v), n)
	}
	return nil
}

// bytes find regex all;
func zfdrxa(v U1, rss s) []U1 {
	re, e := regexp.Compile(s(rss))
	if e == nil {
		return re.FindAll(v, -1)
	}
	return nil
}

// bytes replace regex all;
func zrxrpa(v U1, rss s, rep s) U1 {
	re, e := regexp.Compile(s(rss))
	if e == nil {
		return re.ReplaceAll(v, U1(rep))
	}
	return nil
}

// bytes regex find all match and replace;
func zrex(source []byte, regex, repw string, n int) []byte {
	re, ree := regexp.Compile(regex)
	if ree != nil {
		panic(ree)
	}
	return zrexi(source, re, repw, n)
}

// bytes reepace by regex express inner;$n引用匹配;
func zrexi(source []byte, re *regexp.Regexp, repw string, n int) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}
		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	maes := re.FindAllSubmatchIndex(source, -1)
	var newpath []byte
	tagcnt := 0
	pre := 0
	nn := 0
	for _, ma := range maes {
		newpath = append(newpath, source[pre:ma[0]]...)
		gma := ma
		for _, rl := range rls {
			if len(rl) == 3 && (rl[0] == '$' || rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := source[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else if len(rl) == 2 && (rl[0] == '$' || rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := source[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else {
				newpath = append(newpath, []byte(rl)...)
			}
		}
		pre = ma[1]
		nn += 1
		if n > 0 && nn >= n {
			break
		}
	}
	newpath = append(newpath, source[pre:]...)
	if tagcnt > 0 && s(newpath) == repw {
		return source
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

// bytes full match  regex repalce by expression #0 #1...;
func zrexf(source []byte, find, repw string) []byte {
	re, ree := regexp.Compile(find)
	if ree != nil {
		return source
	}
	return zrexfi(source, re, repw)
}

// bytes replace by regex full match expression;$0引用匹配;
func zrexfi(source []byte, re *regexp.Regexp, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	gma := re.FindSubmatchIndex(source)
	var newpath []byte
	tagcnt := 0
	for _, rl := range rls {
		if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gma) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gma[2*maind]:gma[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gma) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gma[2*maind]:gma[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else {
			newpath = append(newpath, []byte(rl)...)
		}
	}
	if tagcnt > 0 && s(newpath) == repw {
		return source
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

// bytes repace by regex full match expression;#n引用匹配;
func zrexfma(source []byte, gmaes []int, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && (repw[ri] == '#' || repw[ri] == '\\') && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && (repw[ri] == '#' || repw[ri] == '\\') && repw[ri+1] >= '0' && repw[ri+1] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	var newpath []byte
	tagcnt := 0
	for _, rl := range rls {
		if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gmaes) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gmaes[2*maind]:gmaes[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
			maind := sI(rl[1:])
			if 2*maind >= len(gmaes) {
				newpath = append(newpath, []byte(rl)...)
				tagcnt += 1
			} else {
				mastr := source[gmaes[2*maind]:gmaes[2*maind+1]]
				newpath = append(newpath, []byte(mastr)...)
			}
		} else {
			newpath = append(newpath, []byte(rl)...)
		}
	}
	if s(newpath) == repw && tagcnt > 0 {
		return source
	}
	if len(newpath) == 0 {
		return source
	} else {
		return newpath
	}
}

// bytes replace by regex find all math;#n引用匹配;正则表达式查找所有的匹配结果替换;regexp sub match all replace with;
func zrxrpma(source []byte, maes [][]int, repw string) []byte {
	ls := []string{}
	tm := []byte{}
	for ri := 0; ri < len(repw); ri += 1 {
		if ri+3 < len(repw) && repw[ri] == '\\' && repw[ri+1] == 'x' && (repw[ri+2] >= '0' && repw[ri+2] <= '9' || repw[ri+2] >= 'a' && repw[ri+2] <= 'f' || repw[ri+2] >= 'A' && repw[ri+2] <= 'F') && (repw[ri+3] >= '0' && repw[ri+3] <= '9' || repw[ri+3] >= 'a' && repw[ri+3] <= 'f' || repw[ri+3] >= 'A' && repw[ri+3] <= 'F') {
			v64, v64e := strconv.ParseUint(repw[ri+2:ri+2+2], 16, 8)
			if v64e == nil {
				tm = append(tm, byte(v64))
			}
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '\\' && (repw[ri+1] >= '0' && repw[ri+1] <= '9' || repw[ri+1] == '\\' || repw[ri+1] == '#' || repw[ri+1] == '%' || repw[ri+1] == 'n' || repw[ri+1] == 'r' || repw[ri+1] == 't') {
			if repw[ri+1] >= '0' && repw[ri+1] <= '9' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, repw[ri+1:ri+2])
				ri += 1
			} else if repw[ri+1] == 'n' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\n")
				ri += 1
			} else if repw[ri+1] == 'r' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\r")
				ri += 1
			} else if repw[ri+1] == 't' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\t")
				ri += 1
			} else if repw[ri+1] == '\\' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "\\")
				ri += 1
			} else if repw[ri+1] == '%' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "%")
				ri += 1
			} else if repw[ri+1] == '#' {
				if len(tm) > 0 {
					ls = append(ls, string(tm))
					tm = tm[:0]
				}
				ls = append(ls, "#")
				ri += 1
			} else {
				tm = append(tm, '\\')
			}

		} else if ri+2 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' && repw[ri+1] <= '9' && repw[ri+2] >= '0' && repw[ri+2] <= '9' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+3]
			ls = append(ls, matag)
			ri += 2
		} else if ri+1 < len(repw) && repw[ri] == '#' && repw[ri+1] >= '0' {
			if len(tm) > 0 {
				ls = append(ls, string(tm))
				tm = tm[:0]
			}
			matag := repw[ri : ri+2]
			ls = append(ls, matag)
			ri += 1
		} else {
			tm = append(tm, repw[ri])
		}
	}
	if len(tm) > 0 {
		ls = append(ls, string(tm))
		tm = tm[:0]
	}
	rls := ls
	var newctt []byte
	pre := 0
	tagcnt := 0
	for _, gma := range maes {
		newctt = append(newctt, source[pre:gma[0]]...)
		src := source[gma[0]:gma[1]]
		pre = gma[1]
		var newpath []byte
		for _, rl := range rls {
			if len(rl) == 3 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' && rl[2] >= '0' && rl[2] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := src[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else if len(rl) == 2 && (rl[0] == '#' || rl[0] == '@') && rl[1] >= '0' && rl[1] <= '9' {
				maind := sI(rl[1:])
				if 2*maind >= len(gma) {
					newpath = append(newpath, []byte(rl)...)
					tagcnt += 1
				} else {
					mastr := src[gma[2*maind]:gma[2*maind+1]]
					newpath = append(newpath, []byte(mastr)...)
				}
			} else {
				newpath = append(newpath, []byte(rl)...)
			}
		}
		newctt = append(newctt, newpath...)
	}
	if tagcnt > 0 && repw == s(newctt) {
		return source
	}
	newctt = append(newctt, source[pre:]...)
	return newctt
}

// bytes test regex match;
func stestrx(v s, rss s) bool {
	re, e := regexp.Compile(s(rss))
	if e == nil {
		return re.MatchString(v)
	}
	return false
}

// bytes test regex match;
func ztestrx(v U1, rss s) bool {
	re, e := regexp.Compile(s(rss))
	if e == nil {
		return re.Match(v)
	}
	return false
}

// bytes has prefix;
func zhp(v U1, pre s) bool {
	return bytes.HasPrefix(v, U1(pre))
}

// bytes has suffix;
func zhs(v U1, suf s) bool {
	return bytes.HasSuffix(v, U1(suf))
}

// bytes count bytes;
func zcnt(v, fc U1) int {
	return cnt(v, fc)
}

// repeat bytes ;
func rez(v U1, n int) U1 {
	return repeat(v, n)
}

// repeat strings ;
func res(a any, n int) s {
	var v string
	switch va := a.(type) {
	case byte:
		v = s([]byte{va})
	case rune:
		v = s([]rune{va})
	default:
		v = as(a)
	}
	sv := []byte{}
	for i := 0; i < n; i += 1 {
		sv = append(sv, U1(v)...)
	}
	return s(sv)
}

// [][]byte quick sort
func zqs(ss []U1) {
	qs[[]byte](zcmp, ss)
}

// type bit number
func tybn(a any) i8 {
	return i8(reflect.TypeOf(a).Bits())
}

// integer and unsigned bit get
func BitGet[T Integer](val T, start, end int64) T {
	return val << (tybn(val) - end) >> (start + (tybn(val) - end))
}

// integer and unsigned bits put
func BitPut[T Integer](val T, start, end int64, svin T) T {
	x := ^(((T(1) << (end - start)) - 1) << start)
	return (val & x) | ((svin & ((1 << (end - start)) - 1)) << start)
}

func zgn[A Number](b []byte, start, end A) (val A) {
	return A(zgu(b, u8(start), u8(end)))
}

// bytes get uint64; 0 from b left to right;if b length 0 return 0;
func zgu(b []byte, start, end uint64) (val uint64) {
	if len(b) == 0 || start == end {
		return 0
	}
	n := start / 8
	valn := end - start
	lcnt := modmiss[uint64](start, 8)
	//wpr("zgu n",n,"valn",valn,"lcnt",lcnt)
	if valn < 8 && valn <= lcnt {
		if end%8 != 0 {
			//wpr("zgu b[n]",b[n], I(start%8), I(end%8))
			return uint64(uumg(b[n], I(start%8), I(end%8)))
		} else {
			//wpr("zgu b[n]",b[n], I(start%8), I(8))
			return uint64(uumg(b[n], I(start%8), I(8)))
		}
	} else {
		if lcnt > 0 {
			val = uint64(uurg(b[n], I(lcnt))) << (valn - lcnt)
			//wpr("zgu val",val)
			n += 1
		}
		n2 := (valn - lcnt) / 8
		for i := uint64(0); i < n2; i += 1 {
			val |= uint64(b[n+i]) << (valn - (lcnt + (i+1)*8))
			//wpr("zgu val",val)
		}
		if (valn-lcnt)%8 > 0 {
			m := n + n2
			val |= uint64(uulg(b[m], I(valn-lcnt)%8))
			//wpr("zgu val",val)
		}
		//wpr("zgu val",val)
		return val
	}
}

// bytes set uint64;
func zsn[A Number](b []byte, start, end, val A) error {
	return zsu(b, u8(start), u8(end), u8(val))
}
func zsu(b []byte, start, end, val uint64) error {
	if start == end {
		return nil
	}
	n := start / 8
	valn := end - start
	lcnt := modmiss[uint64](start, 8)
	if valn <= 8 && valn <= lcnt {
		if end%8 != 0 {
			b[n] = uums(b[n], int(start%8), int(end%8), byte(val))
		} else {
			b[n] = uums(b[n], int(start%8), int(8), byte(val))
		}
		return nil
	} else {
		if lcnt > 0 {
			b[n] = uurs(b[n], int(lcnt), byte(val>>(valn-lcnt)))
			n += 1
		}
		n2 := (valn - lcnt) / 8
		for i := u8(0); i < n2; i += 1 {
			b[n+i] = byte(val >> (valn - (lcnt + (i+1)*8)))
		}
		if (valn-lcnt)%8 != 0 {
			m := n + n2
			b[m] = uuls(b[m], int(valn-lcnt)%8, byte(val))
		}
		return nil
	}
}

func zputdle(v U1, start, cnt, val int64) (er error) {
	for i := i8(0); i < cnt; i += 1 {
		v[start+i] = byte(val >> i)
	}
	return er
}

func zputdbe(v U1, start, cnt, val int64) (er error) {
	for i := i8(0); i < cnt; i += 1 {
		v[start+i] = byte(val >> (cnt - i - 1))
	}
	return er
}

func zgetdle(v U1, start, cnt int64) (val int64) {
	for i := i8(0); i < cnt; i += 1 {
		val |= int64(v[start+i]) << i
	}
	return val
}

func zgetdbe(v U1, start, cnt int64) (val int64) {
	for i := i8(0); i < cnt; i += 1 {
		val |= int64(v[start+i]) << (cnt - i - 1)
	}
	return val
}

func zputd(b U1, start, end, val int64) error {
	return zsn[int64](b, start, end, val)
	// n := start / 8
	// if start%8 != 0 {
	// 	scnt := 8 - start%8
	// 	if end-start < scnt {
	// 		scnt = end - start
	// 	}
	// 	if end-start <= 8 && end < start+(8-start%8) {
	// 		b[n] = uums(b[n], int(start%8), int(end%8-start%8), byte(val))
	// 		return nil
	// 	}
	// 	b[n] = uurs(b[n], int(scnt), byte(val>>(end-start-scnt)))
	// 	n2 := (end - start - (8 - start%8)) / 8
	// 	for i := i8(0); i < n2; i += 1 {
	// 		b[n+i+1] = byte(val >> ((end - start) - (scnt + i*8) - 8))
	// 	}
	// 	if (end-start-scnt)%8 != 0 {
	// 		m := n + n2 + 1
	// 		if ((end-start)-(8-start%8))%8 >= 0 {
	// 			b[m] = uuls(b[m], int(end-start-scnt)%8, byte(val))
	// 		}
	// 	}
	// 	return nil
	// } else {
	// 	n2 := (end - start) / 8
	// 	for i := i8(0); i < n2; i += 1 {
	// 		b[n+i] = byte(val >> ((end - start) - i*8 - 8))
	// 	}
	// 	if end%8 != 0 {
	// 		m := n + n2
	// 		mv := 8 - start%8
	// 		if mv == 8 {
	// 			mv = 0
	// 		}
	// 		b[m] = uuls(b[m], int((end-start)-mv)%8, byte(val))
	// 	}
	// 	return nil
	// }
}

// bytes get int64
func zgetd(b U1, start, end int64) (val int64) {
	return zgn[int64](b, start, end)
	// if len(b) == 0 {
	// 	return 0
	// }
	// n := start / 8
	// if start%8 == 0 {
	// 	n2 := (end - start) / 8
	// 	for i := int64(0); i < n2; i += 1 {
	// 		val = val<<8 | int64(b[n+i])
	// 	}
	// 	if end%8 != 0 {
	// 		val = val<<((end-start)%8) | int64(b[n+n2]>>(int(end-start)%8))
	// 	}
	// 	return val
	// } else {
	// 	lsiz := 8 - start%8
	// 	if end-start < lsiz {
	// 		lsiz = end - start
	// 		return i8(b[n]<<start%8) >> (8 - (start%8 + lsiz))
	// 	} else {
	// 		val = int64((b[n] << (8 - lsiz)) >> lsiz)
	// 	}
	// 	n2 := ((end - start) - lsiz) / 8
	// 	for i := int64(0); i < n2; i += 1 {
	// 		val = val<<8 | int64(b[n+i+1])
	// 	}
	// 	if end%8 != 0 {
	// 		if ((end-start)-lsiz)%8 >= 0 {
	// 			val = val<<(((end-start)-lsiz)%8) | int64(b[n+n2+1]>>(int((end-start)-lsiz)%8))
	// 		}
	// 	}
	// 	return val
	// }
}

// integer put bit right start
func putrs[T Integer](val, start, end, sv T) T {
	o1 := val << (reflect.TypeOf(val).Bits() - I(start)) >> (reflect.TypeOf(val).Bits() - I(start))
	sv = sv << (reflect.TypeOf(val).Bits() - I(end-start)) >> end
	o3 := val >> end << end
	return o1 | sv | o3
}

// integer get bit right start
func getrs[T Integer](val, start, end T) T {
	return val << (reflect.TypeOf(val).Bits() - I(end)) >> (reflect.TypeOf(val).Bits() - I(end-start))
}

// integer put bit left start
func putls[T Integer](val, start, end, sv T) T {
	o1 := val >> (reflect.TypeOf(val).Bits() - I(start)) << (reflect.TypeOf(val).Bits() - I(start))
	sv = sv << (reflect.TypeOf(val).Bits() - I(end-start)) >> start
	o3 := val << end >> end
	return o1 | sv | o3
}

// integer get bit left start
func getls[T Integer](val, start, end T) T {
	return val << start >> (reflect.TypeOf(val).Bits() - I(end-start))
}

// bytes cloe
func zclo(a U1) U1 {
	v := make(U1, len(a))
	copy(v, a)
	return v
}

// bytes step clone bytes
func zstepclo(bs []byte) []byte {
	bs2 := make([]byte, numstep[int](len(bs), 512))
	copy(bs2, bs)
	bs2 = bs2[:len(bs)]
	return bs2
}

// bytes cap all clone
func zcapclo(a U1) U1 {
	v := make(U1, cap(a))
	copy(v[:cap(v)], a[:cap(a)])
	return v[:len(a)]
}

// char is punct
func isp(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	return unicode.IsPunct(c)
}

// char is english alpha
func isa(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
		return true
	}
	return false
}

// char is alpha upper
func isup(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'A' && c <= 'Z' {
		return true
	}
	return false
}

// char is alpha lower
func islo(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'a' && c <= 'z' {
		return true
	}
	return false
}

// is alpha digit
func isad(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
		return true
	}
	return false
}

// is digit
func isd(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if c >= '0' && c <= '9' {
		return true
	}
	return false
}

// char is ident rune of english or chinese char or digit or _ string;
func isid(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rss := []rune(q)
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(isa(r) || isd(r) || cncm[r] || r == '_') {
				return false
			}
		}
		return true
	case U1:
		rss := []rune(s(q))
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(isa(r) || isd(r) || cncm[r] || r == '_') {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if isa(c) || isd(c) || cncm[c] || c == '_' {
		return true
	}
	return false
}

// char is english or chinese char or digit
func isecd(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rss := []rune(q)
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(isa(r) || isd(r) || cncm[r]) {
				return false
			}
		}
		return true
	case U1:
		rss := []rune(s(q))
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(isa(r) || isd(r) || cncm[r]) {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if cncm == nil {
		loadcncm()
	}
	if isa(c) || isd(c) || cncm[c] {
		return true
	}
	return false
}

// char is english or chinese char
func isec(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rss := []rune(q)
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(isa(r) || cncm[r]) {
				return false
			}
		}
		return true
	case U1:
		rss := []rune(s(q))
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(isa(r) || cncm[r]) {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if cncm == nil {
		loadcncm()
	}
	if isa(c) || cncm[c] {
		return true
	}
	return false
}

// char is chinese char
func iscn(v any) bool {
	var c rune
	switch q := v.(type) {
	case s:
		rss := []rune(q)
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(cncm[r]) {
				return false
			}
		}
		return true
	case U1:
		rss := []rune(s(q))
		if len(rss) == 0 {
			return false
		}
		for _, r := range rss {
			if !(cncm[r]) {
				return false
			}
		}
		return true
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	default:
		E("type error", tn(v), v)
	}
	if cncm == nil {
		loadcncm()
	}
	return cncm[c]
}

// char is tab or blank
func istb(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	case s:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\t') {
				return false
			}
		}
		return true
	case U1:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\t') {
				return false
			}
		}
		return true
	default:
		E("type error", tn(v), v)
	}
	if c == ' ' || c == '\t' {
		return true
	}
	return false
}

// char is white space;
func isws(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	case s:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\r' || c == '\n' || c == '\t') {
				return false
			}
		}
		return true
	case U1:
		if len(q) == 0 {
			return false
		}
		for _, c := range q {
			if !(c == ' ' || c == '\r' || c == '\n' || c == '\t') {
				return false
			}
		}
		return true
	default:
		E("type error", tn(v), v)
	}
	if c == ' ' || c == '\r' || c == '\n' || c == '\t' {
		return true
	}
	return false
}

// char is newline space;
func isns(v any) bool {
	var c rune
	switch q := v.(type) {
	case byte:
		c = rune(q)
	case rune:
		c = rune(q)
	case uint16:
		c = rune(q)
	case s:
		if len(q) == 0 {
			return false
		}
		nlcnt := 0
		for _, c := range q {
			switch c {
			case ' ', '\t':
				continue
			case '\r', '\n':
				nlcnt += 1
			default:
				return false
			}
		}
		if nlcnt > 0 {
			return true
		}
		return false
	case U1:
		if len(q) == 0 {
			return false
		}
		nlcnt := 0
		for _, c := range q {
			switch c {
			case ' ', '\t':
				continue
			case '\r', '\n':
				nlcnt += 1
			default:
				return false
			}
		}
		if nlcnt > 0 {
			return true
		}
		return false
	default:
		E("type error", tn(v), v)
	}
	if c == '\r' || c == '\n' {
		return true
	}
	return false
}

func loadcncm() {
	cncres := []rune(cnc)
	for i := 0; i < len(cncres); i += 1 {
		cncm[cncres[i]] = true
	}
}

// rune to lower
func rulo(c rune) rune {
	if ruisup(c) {
		return c + 32
	}
	return c
}

// rune to upper
func ruup(c rune) rune {
	if ruislo(c) {
		return c - 32
	}
	return c
}

// byte to lower
func uulo(c byte) byte {
	if uuisup(c) {
		return c + 32
	}
	return c
}

// byte to upper
func uuup(c byte) byte {
	if uuislo(c) {
		return c - 32
	}
	return c
}

// string print
func sp(fts s, vals ...any) s {
	return fmt.Sprintf(fts, vals...)
}

func shex(a s) s {
	v := U1{}
	sz := U1(a)
	for i := 0; i < len(sz); i += 1 {
		v = append(v, U1(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func zhex(sz U1) s {
	v := U1{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, U1(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func fhex(fv f8) s {
	a8 := math.Float64bits(fv)
	sz := make(U1, 8)
	binary.BigEndian.PutUint64(sz, u8(a8))
	v := U1{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, U1(sp("%02X", sz[i]))...)
	}
	return s(v)
}

func Ihex(iv int) s {
	sz := make(U1, 8)
	binary.BigEndian.PutUint64(sz, u8(iv))
	v := U1{}
	for i := 0; i < len(sz); i += 1 {
		v = append(v, U1(sp("%02X", sz[i]))...)
	}
	return s(v)
}

// file name funcs;fn=file_name;
// file name from now time
// file name standardise
func fnstd(namedata string) string {
	namedata = regexp.MustCompile("[ \\r\\t\\n:\\?\\\\\\/\\\"<>\\|\\*]+").ReplaceAllString(namedata, " ")
	namedata = strings.Trim(namedata, " \r\n\t")
	namedata = strings.TrimRight(namedata, ".")
	for i := len(namedata) - 1; i >= 0; i-- {
		if namedata[i] >= 0 && namedata[i] < 32 || namedata[i] == '<' || namedata[i] == '>' || namedata[i] == '|' || namedata[i] == '/' || namedata[i] == '\\' || namedata[i] == ':' || namedata[i] == '?' || namedata[i] == '"' || namedata[i] == '*' || namedata[i] == '%' {
			namedata = namedata[:i] + "%" + fmt.Sprintf("%02x", namedata[i]) + namedata[i+1:]
		}
	}
	namedata = regexp.MustCompile("[ \r\n\t]*/[ \r\n\t]*").ReplaceAllString(namedata, "/")
	return namedata
}

// file naame enode
func fnen(namedata string) string {
	for i := len(namedata) - 1; i >= 0; i-- {
		if namedata[i] >= 0 && namedata[i] < 32 || namedata[i] >= 128 || namedata[i] == '/' || namedata[i] == '\\' || namedata[i] == ':' || namedata[i] == '?' || namedata[i] == '"' || namedata[i] == '%' || namedata[i] == '&' || namedata[i] == '=' || namedata[i] == '$' || namedata[i] == '#' || namedata[i] == '^' || namedata[i] == '{' || namedata[i] == '}' || namedata[i] == ',' || namedata[i] == ';' || namedata[i] == '+' || namedata[i] == '*' || namedata[i] == '<' || namedata[i] == '>' || namedata[i] == '|' {
			namedata = namedata[:i] + "%" + fmt.Sprintf("%02x", namedata[i]) + namedata[i+1:]
		}
	}
	return namedata
}

// file naame decode
func fnde(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '%' && i+3 <= len(name) && (name[i+1] >= '0' && name[i+1] <= '9' || name[i+1] >= 'a' && name[i+1] <= 'f' || name[i+1] >= 'A' && name[i+1] <= 'F') && (name[i+2] >= '0' && name[i+2] <= '9' || name[i+2] >= 'a' && name[i+2] <= 'f' || name[i+2] >= 'A' && name[i+2] <= 'F') {
			val, vale := strconv.ParseInt(name[i : i+3][1:], 16, 32)
			if vale == nil {
				name = name[:i] + string([]byte{byte(val)}) + name[i+3:]
			}
		}
	}
	return name
}

// file name encode filename
func fienfn(fp string) string {
	name := fp
	fpi := slia(fp, "/\\")
	if fpi != -1 {
		name = fp[fpi+1:]
	}
	fpdi := fp[:fpi+1]
	newnbs := make([]byte, len(name)*3)
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	return fpdi + string(newnbs)
}

// file path name decode filename
func fidefn(fp string) string {
	name := fp
	fpi := slia(fp, "/\\")
	if fpi != -1 {
		name = fp[fpi+1:]
	}
	fpdi := fp[:fpi+1]
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return fpdi + string(newnbs)
}

// encode file name=fn
func enfn(name string) string {
	var newnbs U1
	i := 0
	if len(name) > 0 && name[len(name)-1] == '.' {
		name = name[:len(name)-1] + fmt.Sprintf("%%%02x", '.')
	}
	for ; i < len(name); i += 1 {
		if name[i] >= 0 && name[i] < 32 || name[i] == 127 || name[i] == '\\' || name[i] == '/' || name[i] == '|' || name[i] == ':' || name[i] == '*' || name[i] == '?' || name[i] == '<' || name[i] == '>' {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		} else if name[i] == '%' {
			newnbs = append(newnbs, []byte("%%")...)
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	if len(name) > 0 && name[0] == ' ' {
		newnbs = append([]byte("%20"), newnbs[1:]...)
	}
	if len(name)-1 >= 0 && name[len(name)-1] == ' ' {
		newnbs = append(newnbs[:len(newnbs)-1], []byte("%20")...)
	}
	rightdotcnt := 0
	for i := len(newnbs) - 1; i >= 0; i-- {
		if newnbs[i] == '.' {
			rightdotcnt += 1
		} else {
			break
		}
	}
	if rightdotcnt > 0 {
		newnbs = newnbs[:len(newnbs)-rightdotcnt]
		for i := 0; i < rightdotcnt; i++ {
			newnbs = append(newnbs, []byte(fmt.Sprintf("%%%02x", name[i]))...)
		}
	}
	str := string(newnbs)
	return str
}

// decode file name=fn
func defn(name string) string {
	newnbs := []byte{}
	for i := 0; i < len(name); i += 1 {
		if name[i] == '%' {
			if i+1 < len(name) && name[i+1] == '%' {
				newnbs = append(newnbs, '%')
				i += 1
			} else if i+3 <= len(name) {
				hex := name[i+1 : i+3]
				val, vale := strconv.ParseInt(hex, 16, 32)
				if vale == nil {
					newnbs = append(newnbs, byte(val))
					i += 2
				} else {
					newnbs = append(newnbs, '%')
				}
			} else {
				newnbs = append(newnbs, '%')
			}
		} else {
			newnbs = append(newnbs, name[i])
		}
	}
	return string(newnbs)
}

// base64
func b64en(v U1) (r s) {
	return base64.StdEncoding.EncodeToString(v)
}

func b64de(v s) (r U1) {
	r, _ = base64.StdEncoding.DecodeString(v)
	return r
}

// go routine id
func gid() int {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	idField := strings.Fields(strings.TrimPrefix(string(buf[:n]), "goroutine "))[0]
	id, err := strconv.Atoi(idField)
	if err != nil {
		E(fmt.Sprintf("cannot get goroutine id: %v", err))
	}
	return id
}

// quicksort and intersect
func qsintersect[T any](cmpf func(a, b T) int, valss ...[]T) (c []T) {
	sortedvss := [][]T{}
	for _, a := range valss {
		a1 := qs[T](cmpf, a)
		sortedvss = append(sortedvss, a1)
	}
	return intersect[T](cmpf, sortedvss...)
}

// direct intersect
func intersect[T any](cmpf func(a, b T) int, sortedvss ...[]T) (c []T) {
	aslen := make([]int, len(sortedvss))
	aseof := func(asle []int) bool {
		for n, i := range asle {
			if i >= len(sortedvss[n]) {
				return true
			}
		}
		return false
	}
	tf := make([]T, len(sortedvss))
	for true {
		if aseof(aslen) {
			break
		}
		tf = tf[:0]
		for n, _ := range sortedvss {
			tf = append(tf, sortedvss[n][aslen[n]])
		}
		tf = qs[T](cmpf, tf)
		if len(tf)-1 < 0 {
			return nil
		}
		mv := tf[len(tf)-1]
		bs := true
		for i := 0; i < len(tf); i += 1 {
			if cmpf(tf[i], mv) != 0 {
				bs = false
				break
			}
		}
		if bs {
			for n, _ := range aslen {
				aslen[n] += 1
			}
			c = append(c, mv)
		} else {
			for n, _ := range sortedvss {
				for aslen[n] < len(sortedvss[n]) && cmpf(sortedvss[n][aslen[n]], mv) < 0 {
					aslen[n] += 1
				}
			}
		}
	}
	return c
}

func zsortn(v U1, n int) U1 {
	left := 0
	right := len(v)/n - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p*n : p*n+n]
	i, j := left, right
	for i <= j {
		for j >= p && bytes.Compare(v[j*n:j*n+n], temp) >= 0 {
			j--
		}
		if j > p {
			copy(v[p*n:p*n+n], v[j*n:j*n+n])
			p = j
		}
		for i <= p && bytes.Compare(v[i*n:i*n+n], temp) <= 0 {
			i++
		}
		if i < p {
			copy(v[p*n:p*n+n], v[i*n:i*+n])
			p = i
		}
	}
	copy(v[p*n:p*n+n], temp)
	if p-left > 1 {
		zsortn(v[left*n:p*n], n)
	}
	if right-p > 1 {
		zsortn(v[p*n+n:right*n+n], n)
	}
	return v
}

// sort [][]bytes
func zzsort(v []U1) []U1 {
	left := 0
	right := len(v) - 1
	if right <= left {
		return v
	}
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && zcmp(v[j], temp) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && zcmp(v[i], temp) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		zzsort(v[left:p])
	}
	if right-p > 1 {
		zzsort(v[p+1 : right+1])
	}
	return v
}

// bytes integer usorted intersect
func zits(n int, valss ...[]byte) (c []byte) {
	sortedvss := [][]byte{}
	for _, a := range valss {
		a1 := zsortn(a, n)
		sortedvss = append(sortedvss, a1)
	}
	return zzsortintersect(n, sortedvss...)
}

// bytes integer sorted intersect
func zzsortintersect(n int, sortedvss ...[]byte) (c []byte) {
	aslen := make([]int, len(sortedvss))
	aseof := func(asle []int) bool {
		for n, i := range asle {
			if i >= len(sortedvss[n]) {
				return true
			}
		}
		return false
	}
	tf := make([][]byte, len(sortedvss))
	for true {
		if aseof(aslen) {
			break
		}
		tf = tf[:0]
		for m, _ := range sortedvss {
			tf = append(tf, sortedvss[m][aslen[m]*n:aslen[m]*n+n])
		}
		tf = zzsort(tf)
		if len(tf)-1 < 0 {
			return nil
		}
		mv := tf[len(tf)-1]
		bs := true
		for i := 0; i < len(tf); i += 1 {
			if zcmp(tf[i], mv) != 0 {
				bs = false
				break
			}
		}
		if bs {
			for m, _ := range aslen {
				aslen[m] += 1
			}
			c = append(c, mv...)
		} else {
			for m, _ := range sortedvss {
				for aslen[m] < len(sortedvss[m]) && zcmp(sortedvss[m][aslen[m]*n:aslen[m]*n+n], mv) < 0 {
					aslen[m] += 1
				}
			}
		}
	}
	return c
}

// file funcs; fi=fle_path;
// file name dot replace;
func firpdot(fipa, repwith string) string {
	di := strings.LastIndex(fipa, ".")
	if di == -1 {
		if strings.HasSuffix(repwith, ".") {
			return fipa + repwith[:len(repwith)-1]
		} else {
			return fipa + repwith
		}
	}
	return fipa[:di+1] + repwith + fipa[di+1:]
}

// file path after last dot insert
func fpaldi(fipa, repwith string) string {
	di := strings.LastIndex(fipa, ".")
	if di == -1 {
		return fipa + "." + repwith
	}
	return fipa[:di+1] + repwith + fipa[di+1:]
}

// file path after last slash insert
func fpalsi(fipa, repwith string) string {
	di := strings.LastIndexAny(fipa, "/\\")
	if di == -1 {
		return repwith + fipa
	}
	return fipa[:di+1] + repwith + fipa[di+1:]
}

// file path lastname previous dot add
func fidotpreadd(pa, add s) s {
	p1 := slia(pa, "/\\")
	p2 := sli(pa, ".")
	if p2 > p1 {
		return pa[:p2] + add + pa[p2:]
	}
	return pa + add
}

// file sha1
func fisha1(fp string) s {
	ff, ffe := os.OpenFile(fp, os.O_RDONLY, 0666)
	if ffe == nil {
		defer ff.Close()
		buf := make([]byte, 1024*1024)
		ed, _ := ff.Seek(0, os.SEEK_END)
		ff.Seek(0, os.SEEK_SET)
		s1 := sha1.New()
		for i := i8(0); i < ed; i += 1024 * 1024 {
			rdn := i8(1024 * 1024)
			if ed-i < 1024*1024 {
				rdn = ed - i
			}
			n, ne := ff.Read(buf[:rdn])
			if ne != nil || i8(n) != rdn {
				break
			}
			s1.Write(buf[:rdn])
		}
		return he(s1.Sum(nil))
	}
	return ""
}

// file sha256
func fisha256(fp string) s {
	ff, ffe := os.OpenFile(fp, os.O_RDONLY, 0666)
	if ffe == nil {
		defer ff.Close()
		buf := make([]byte, 1024*1024)
		ed, _ := ff.Seek(0, os.SEEK_END)
		ff.Seek(0, os.SEEK_SET)
		s256 := sha256.New()
		for i := i8(0); i < ed; i += 1024 * 1024 {
			rdn := i8(1024 * 1024)
			if ed-i < 1024*1024 {
				rdn = ed - i
			}
			n, ne := ff.Read(buf[:rdn])
			if ne != nil || i8(n) != rdn {
				break
			}
			s256.Write(buf[:rdn])
		}
		return he(s256.Sum(nil))
	}
	return ""
}

// file path dir get;
func fidi(filepath string) string {
	abspath := paa(filepath)
	i := strings.LastIndexAny(abspath, "/\\")
	if i != -1 {
		return abspath[:i+1]
	} else {
		return ""
	}
}

// file path std;
func fistd(path string) string {
	if path == "" {
		return ""
	}
	if strings.Index(path, "/../") != -1 || strings.Index(path, "/./") != -1 {
		path = paa(path)
	}
	re := regexp.MustCompile("[ ]*[/\\\\]+[ ]*")
	path = re.ReplaceAllString(path, "/")
	ls := strings.Split(path, "/")
	for i, l := range ls {
		if i == 0 {
			if len(l) == 2 && l[1] == ':' {
				ls[i] = strings.ToUpper(ls[i])
				continue
			}
		}
		ls[i] = fnstd(l)
	}
	return strings.Join(ls, "/")
}

// file name standardise
func finastd(fp string) string {
	i := strings.LastIndexAny(fp, "/\\")
	if i != -1 {
		return fp[:i+1] + fnstd(fp[i+1:])
	} else {
		return fnstd(fp)
	}
}

// file exist;
func fie(path string) bool {
	fi, err := os.Stat(path)
	if err == nil {
		if fi.IsDir() {
			return false
		} else {
			return true
		}
	} else {
		return false
	}
}

// file read all
func fir(pa s) (out []byte) {
	ctt, _ := ioutil.ReadFile(pa)
	return ctt
}

// file read all
func fiz(pa s) (out []byte) {
	ctt, _ := ioutil.ReadFile(pa)
	return ctt
}

// file write bytes or string all
func fiw(pa s, w any) error {
	dir := padi(pa)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	switch rv := w.(type) {
	case nil:
		fh, fe := os.OpenFile(pa, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		if fe == nil {
			fh.Close()
			return nil
		}
		return fe
	case string:
		return ioutil.WriteFile(pa, U1(w.(s)), 0666)
	case []string:
		return ioutil.WriteFile(pa, U1(sjoin(w.([]s), "\n")), 0666)
	case []byte:
		return ioutil.WriteFile(pa, w.(U1), 0666)
	case byte:
		return ioutil.WriteFile(pa, []byte{w.(byte)}, 0666)
	case rune:
		rn := s([]rune{w.(rune)})
		return ioutil.WriteFile(pa, U1(rn), 0666)
	case []rune:
		rn := s(w.([]rune))
		return ioutil.WriteFile(pa, U1(rn), 0666)
	case int8:
		return ioutil.WriteFile(pa, []byte{byte(w.(int8))}, 0666)
	case int16:
		v := []byte{byte(w.(int16) >> 8), byte(w.(int16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case int64:
		v := []byte{byte(w.(int16) >> 56), byte(w.(int16) >> 48), byte(w.(int16) >> 40), byte(w.(int16) >> 32), byte(w.(int16) >> 24), byte(w.(int16) >> 16), byte(w.(int16) >> 8), byte(w.(int16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint16:
		v := []byte{byte(w.(uint16) >> 8), byte(w.(uint16) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint32:
		v := []byte{byte(w.(uint32) >> 24), byte(w.(uint32) >> 16), byte(w.(uint32) >> 8), byte(w.(uint32) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case uint64:
		v := []byte{byte(w.(uint64) >> 56), byte(w.(uint64) >> 48), byte(w.(uint64) >> 40), byte(w.(uint64) >> 32), byte(w.(uint64) >> 24), byte(w.(uint64) >> 16), byte(w.(uint64) >> 8), byte(w.(uint64) >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case bool:
		if w.(bool) {
			return ioutil.WriteFile(pa, []byte{1}, 0666)
		} else {
			return ioutil.WriteFile(pa, []byte{0}, 0666)
		}
	case float32:
		u4 := math.Float32bits(w.(float32))
		v := []byte{byte(u4 >> 24), byte(u4 >> 16), byte(u4 >> 8), byte(u4 >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case float64:
		u8 := math.Float64bits(w.(float64))
		v := []byte{byte(u8 >> 56), byte(u8 >> 48), byte(u8 >> 40), byte(u8 >> 32), byte(u8 >> 24), byte(u8 >> 16), byte(u8 >> 8), byte(u8 >> 0)}
		return ioutil.WriteFile(pa, v, 0666)
	case map[string]bool:
		fh, fe := os.OpenFile(pa, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		if fe == nil {
			for k, kb := range rv {
				fh.Write(U1(k))
				fh.Write(U1("\t"))
				fh.Write(U1(bos(kb)))
				fh.Write(U1("\n"))
			}
			fh.Close()
			return nil
		}
		return fe
	default:
		E("type error", tn(w), w)
	}
	return errors.New("save fail.")
}

// file name
func fina(fipath string) string {
	i := strings.LastIndexAny(fipath, "/\\")
	if i != -1 {
		return fipath[i+1:]
	} else {
		return fipath
	}
}

// path name
func pana(path string) string {
	path = strr(path, "/\\")
	i := strings.LastIndexAny(path, "/\\")
	if i != -1 {
		return path[i+1:]
	} else {
		return path
	}
}

// dir name
func dina(path string) string {
	path = strr(path, "/\\")
	i := strings.LastIndexAny(path, "/\\")
	if i != -1 {
		return path[i+1:]
	} else {
		return path
	}
}

// file write all
func fiwmap[A Sortable, B any](pa s, m map[A]B) error {
	dir := padi(pa)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	w := U1{}
	buf := make(U1, 0)
	for k, v := range m {
		var ka, va any = k, v
		kvz := U1{}
		switch ka.(type) {
		case byte:
			kvz = append(kvz, ka.(byte))
		case uint16:
			kvz = append(kvz, u2z(ka.(u2), buf)...)
		case uint32:
			kvz = append(kvz, u4z(ka.(u4), buf)...)
		case uint64:
			kvz = append(kvz, uz(ka.(u8), buf)...)
		case int8:
			kvz = append(kvz, byte(ka.(int8)))
		case int16:
			kvz = append(kvz, d2z(ka.(i2), buf)...)
		case int32:
			kvz = append(kvz, d4z(ka.(i4), buf)...)
		case int64:
			kvz = append(kvz, dz(ka.(i8), buf)...)
		case int:
			kvz = append(kvz, Iz(ka.(I), buf)...)
		case uint:
			kvz = append(kvz, Uz(ka.(U), buf)...)
		case float64:
			kvz = append(kvz, fz(ka.(float64), buf)...)
		case float32:
			kvz = append(kvz, f4z(ka.(float32), buf)...)
		case bool:
			if ka.(bool) {
				kvz = append(kvz, 1)
			} else {
				kvz = append(kvz, 0)
			}
		case s:
			kvz = append(kvz, u4z(leu4(ka.(s)), buf)...)
			kvz = append(kvz, U1(ka.(s))...)
		case U1:
			kvz = append(kvz, u4z(leu4(ka.(U1)), buf)...)
			kvz = append(kvz, U1(ka.(U1))...)
		default:
			E("type error", tn(ka), ka)
		}

		switch va.(type) {
		case byte:
			kvz = append(kvz, va.(byte))
		case uint16:
			kvz = append(kvz, u2z(va.(u2), buf)...)
		case uint32:
			kvz = append(kvz, u4z(va.(u4), buf)...)
		case uint64:
			kvz = append(kvz, uz(va.(u8), buf)...)
		case int8:
			kvz = append(kvz, byte(va.(int8)))
		case int16:
			kvz = append(kvz, d2z(va.(i2), buf)...)
		case int32:
			kvz = append(kvz, d4z(va.(i4), buf)...)
		case int64:
			kvz = append(kvz, dz(va.(i8), buf)...)
		case int:
			kvz = append(kvz, Iz(va.(I), buf)...)
		case uint:
			kvz = append(kvz, Uz(va.(U), buf)...)
		case float64:
			kvz = append(kvz, fz(va.(float64), buf)...)
		case float32:
			kvz = append(kvz, f4z(va.(float32), buf)...)
		case bool:
			if va.(bool) {
				kvz = append(kvz, 1)
			} else {
				kvz = append(kvz, 0)
			}
		case s:
			kvz = append(kvz, u4z(leu4(va.(s)), buf)...)
			kvz = append(kvz, U1(va.(s))...)
		case U1:
			kvz = append(kvz, u4z(leu4(va.(U1)), buf)...)
			kvz = append(kvz, U1(va.(U1))...)
		default:
			E("type error", tn(va), va)
		}
		w = append(w, kvz...)
	}
	return ioutil.WriteFile(pa, enflate(w, 7, nil), 0666)
}

// file read all
func firmap[A Sortable, B any](pa s) (m map[A]B) {
	m = make(map[A]B, 0)
	ctt, _ := ioutil.ReadFile(pa)
	ctt = deflate(ctt, nil)
	var av A
	var bv B
	var a, b any = av, bv
	for i := 0; i < len(ctt); {
		var ky A
		v := reflect.ValueOf(&ky).Elem()
		switch a.(type) {
		case byte:
			v.SetUint(u8(ctt[i]))
			i += 1
		case uint16:
			v.SetUint(u8(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case uint32:
			v.SetUint(u8(binary.BigEndian.Uint32(ctt[i : i+4])))
			i += 4
		case uint64:
			v.SetUint(u8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int8:
			v.SetInt(i8(ctt[i]))
			i += 1
		case int16:
			v.SetInt(i8(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case int32:
			v.SetInt(i8(binary.BigEndian.Uint32(ctt[i : i+2])))
			i += 4
		case int64:
			v.SetInt(i8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int:
			v.SetInt(i8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case uint:
			v.SetUint(u8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case float64:
			v.SetFloat(f8(math.Float64frombits(binary.BigEndian.Uint64(ctt[i : i+8]))))
			i += 8
		case float32:
			v.SetFloat(f8(math.Float32frombits(binary.BigEndian.Uint32(ctt[i : i+4]))))
			i += 8
		case bool:
			if ctt[i] == 0 {
				v.SetBool(false)
			} else {
				v.SetBool(true)
			}
			i += 1
		case s:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			v.SetString(s(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		case U1:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			v.SetBytes(zclo(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		default:
			E("type error", tn(a), a)
		}

		var ve B
		vv := reflect.ValueOf(&ve).Elem()
		i += 1 + I(ctt[0])
		switch b.(type) {
		case byte:
			vv.SetUint(u8(ctt[i]))
			i += 1
		case uint16:
			vv.SetUint(u8(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case uint32:
			vv.SetUint(u8(binary.BigEndian.Uint32(ctt[i : i+4])))
			i += 4
		case uint64:
			vv.SetUint(u8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int8:
			vv.SetInt(i8(ctt[i]))
			i += 1
		case int16:
			vv.SetInt(i8(binary.BigEndian.Uint16(ctt[i : i+2])))
			i += 2
		case int32:
			vv.SetInt(i8(binary.BigEndian.Uint32(ctt[i : i+2])))
			i += 4
		case int64:
			vv.SetInt(i8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case int:
			vv.SetInt(i8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case uint:
			vv.SetUint(u8(binary.BigEndian.Uint64(ctt[i : i+8])))
			i += 8
		case float64:
			vv.SetFloat(f8(math.Float64frombits(binary.BigEndian.Uint64(ctt[i : i+8]))))
			i += 8
		case float32:
			vv.SetFloat(f8(math.Float32frombits(binary.BigEndian.Uint32(ctt[i : i+4]))))
			i += 8
		case bool:
			if ctt[i] == 0 {
				vv.SetBool(false)
			} else {
				vv.SetBool(true)
			}
			i += 1
		case s:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			vv.SetString(s(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		case U1:
			vl := binary.BigEndian.Uint32(ctt[i : i+4])
			vv.SetBytes(zclo(ctt[i+4 : i+4+I(vl)]))
			i += I(vl)
		default:
			E("type error", tn(b), b)
		}
		m[ky] = ve
	}
	return m
}

// file append
func fia(pa s, w U1) (er error) {
	dir := padi(pa)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}

	ff, ffe := os.OpenFile(pa, os.O_RDWR|os.O_CREATE, 0666)
	if ffe == nil {
		ff.Seek(0, os.SEEK_END)
		_, er = ff.Write(w)
		er = ff.Close()
		return er
	} else {
		return ffe
	}
}

// file millisecond time
func fisec(pa string) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime().Unix()
	}
	return 0
}

// file millisecond time
func fims(pa string) int64 {
	st, ste := os.Stat(pa)
	if ste == nil {
		return st.ModTime().UnixMilli()
	}
	return 0
}

// open new file path must
func opennewf(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if er != nil {
		return nil
	}
	return of
}

// open new file path must
func opentruncf(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0666)
	if er != nil {
		return nil
	}
	return of
}

// open file path must
func openf(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if er != nil {
		return nil
	}
	return of
}

// open file path must
func openfseekend(path string) (of *os.File) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		E(mke)
	}
	var er error
	of, er = os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
	if er != nil {
		return nil
	}
	of.Seek(0, os.SEEK_END)
	return of
}

// open new file path error
func opennewfe(path string) (of *os.File, er error) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		return nil, mke
	}
	return os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0666)
}

// open file path must
func openfe(path string) (of *os.File, er error) {
	dir := padi(path)
	mke := os.MkdirAll(dir, 0666)
	if dir != "" && mke != nil {
		return nil, mke
	}
	return os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0666)
}

func fsize(fh *os.File) int64 {
	cur, seeke := fh.Seek(0, os.SEEK_CUR)
	if seeke == nil {
		ed, seeke := fh.Seek(0, os.SEEK_END)
		fh.Seek(cur, os.SEEK_SET)
		if seeke == nil {
			return ed
		}
	}
	return -1
}

// file funcs
func fistat(fpa s) fs.FileInfo {
	st, ste := os.Stat(fpa)
	if ste == nil {
		return st
	}
	return nil
}

// file read at;
func firdat(path string, pos, rdn int64) (da []byte) {
	fh := openf(path)
	bf := make([]byte, rdn)
	rn, rde := fh.ReadAt(bf, pos)
	fh.Close()
	if rde == nil {
		return bf[:rn]
	}
	return nil
}

// file write at:
func fiwrat(path string, pos int64, da []byte) (er error) {
	fh := openf(path)
	_, er = fh.WriteAt(da, pos)
	fh.Close()
	return er
}

// file truncate to size
func fitrunc(path string, newsize int64) (er error) {
	fh := openf(path)
	er = fh.Truncate(newsize)
	fh.Close()
	return er
}

// file size
func fisi(path string) (size int64) {
	st, ste := os.Stat(path)
	if ste == nil {
		return st.Size()
	}
	return 0
}

// make path all dir
func mkdi(dir string) error {
	return os.MkdirAll(dir, 0666)
}

// dir funcs;di=dir_path;
// is empty dir
func isemdi(dir string) bool {
	de, er := os.ReadDir(dir)
	if er == nil && len(de) == 0 {
		return true
	} else {
		return false
	}
}

// dir regex filter max mod time
func diflmamt(root, dir string, sre *regexp.Regexp) (mt time.Time) {
	if dir == "" {
		return mt
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				dtr := diflmamt(root, dir+ent.Name(), sre)
				if dtr.After(mt) {
					mt = dtr
				}
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa[len(root):]) {
					ft := fimt(dir + ent.Name())
					if ft.After(mt) {
						mt = ft
					}
				}
			}
		}
	}
	return mt
}

// dir filter with regex and mod time
func diflrxmt(dir string, aftti time.Time, sre *regexp.Regexp, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diflrxmt(dir+ent.Name(), aftti, sre, allfile)
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa) {
					fmt := fimt(fpa)
					if aftti.Before(fmt) {
						*allfile = append(*allfile, dir+ent.Name())
					}
				}
			}
		}
	}
	return ene
}

// dir regex get files
func diflrx(root, dir string, sre *regexp.Regexp, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diflrx(root, dir+ent.Name(), sre, allfile)
			} else {
				fpa := dir + ent.Name()
				if sre.MatchString(fpa[len(root):]) {
					*allfile = append(*allfile, dir+ent.Name())
				}
			}
		}
	}
	return ene
}

// dir star match get all file;
func diflword(root, dir string, searchword s, allfile *[]string) error {
	if dir == "" {
		return nil
	}
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil || len(en) > 0 {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || ent.IsDir() == false && ent.Type()&os.ModeSymlink != 0 {
				diflword(root, dir+ent.Name(), searchword, allfile)
			} else {
				fpa := dir + ent.Name()
				if sm(searchword, fpa[len(root):]) {
					*allfile = append(*allfile, dir+ent.Name())
				}
			}
		}
	}
	return ene
}

// dir filter regex get size and modtime;
func diflrxgetsimt(root, dir s, regex *regexp.Regexp, filepaths *[]string, fsizes, fmodsecs *[]int64) error {
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || 0x8000000 == ent.Type() {
				diflrxgetsimt(root, dir+ent.Name(), regex, filepaths, fsizes, fmodsecs)
			} else {
				fipa := dir + ent.Name()
				fipa = fipa[len(root):]
				if regex.MatchString(fipa) {
					info, infoe := ent.Info()
					if infoe == nil {
						*filepaths = append(*filepaths, dir+ent.Name())
						*fsizes = append(*fsizes, info.Size())
						*fmodsecs = append(*fmodsecs, info.ModTime().Unix())
					}
				}
			}
		}
	}
	return ene
}

// dir filter star match get all filename size modtime;;
func diflsmgetsimt(root, dir s, sme s, filepaths *[]string, fsizes, fmodsecs *[]int64) error {
	if root == "" {
		root = dir
	}
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() || 0x8000000 == ent.Type() {
				diflsmgetsimt(root, dir+ent.Name(), sme, filepaths, fsizes, fmodsecs)
			} else {
				fipa := dir + ent.Name()
				fipa = fipa[len(root):]
				if sm(sme, fipa) {
					info, infoe := ent.Info()
					if infoe == nil {
						*filepaths = append(*filepaths, dir+ent.Name())
						*fsizes = append(*fsizes, info.Size())
						*fmodsecs = append(*fmodsecs, info.ModTime().Unix())
					}
				}
			}
		}
	}
	return ene
}

// func distd(path string) string {
// 	path += "/"
// 	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, PS)
// }

// dir standardnise
func distd(path string) string {
	if path == "." || path == "" {
		return curdir()
	}
	if path == "." || path == "./" || path == ".\\" {
		path, _ = os.Getwd()
	} else if path == ".." || path == "../" || path == "..\\" {
		workdir, _ := os.Getwd()
		path = workdir[:strings.LastIndexAny(workdir, "/\\")]
	}
	if strings.Index(path, "/../") != -1 || strings.Index(path, "/./") != -1 {
		path = paa(path)
	}
	re := regexp.MustCompile("[ ]*[/\\\\]+[ ]*")
	path = re.ReplaceAllString(path, "/")
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	ls := strings.Split(path, "/")
	for i, l := range ls {
		if i == 0 {
			if len(l) == 2 && l[1] == ':' {
				ls[i] = strings.ToUpper(ls[i])
				continue
			}
		}
		ls[i] = fnstd(l)
	}
	return strings.Join(ls, "/")
}

func dird(path string) []fs.DirEntry {
	des, _ := os.ReadDir(path)
	return des
}

// current work dir
func dicur() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// current work dir
func curdir() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// dir parent dir
func dipa(dipath string) (pa string) {
	if dipath == "" {
		dipath = dicur()
	}
	sepi := slia(dipath, "/\\")
	if sepi != -1 {
		return dipath[:sepi+1]
	} else {
		return ""
	}
}

// dir current name
func dicn() string {
	appdir, _ := os.Getwd()
	appdir = strings.Replace(appdir, "\\", "/", -1)
	appdir = str(appdir, "/\\")
	p := strings.LastIndex(appdir, "/")
	if p != -1 {
		return appdir[p+1:]
	} else {
		return "empty_current_name"
	}
}

// dir func all dir
func dialldi(dipa s, dof func(path string, islink bool, di fs.DirEntry) error) error {
	dipa = distd(dipa)
	dis, _ := os.ReadDir(dipa)
	for _, di := range dis {
		if di.IsDir() {
			dorl := dof(dipa+di.Name()+"/", di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
			dirl := dialldi(dipa+di.Name()+"/", dof)
			if dirl != nil {
				return dirl
			}
		}
	}
	return nil
}

// dir func all file
func diallfi(dipa s, dof func(path string, islink bool, di fs.DirEntry) error) error {
	dipa = distd(dipa)
	dis, _ := os.ReadDir(dipa)
	for _, di := range dis {
		if di.IsDir() {
			dirl := diallfi(dipa+di.Name()+"/", dof)
			if dirl != nil {
				return dirl
			}
		} else {
			dorl := dof(dipa+di.Name(), di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
		}
	}
	return nil
}

func diall(dipa s, dof func(path string, isdir, islink bool, di fs.DirEntry) error) error {
	dipa = distd(dipa)
	dis, _ := os.ReadDir(dipa)
	for _, di := range dis {
		if di.IsDir() {
			dorl := dof(dipa+di.Name()+"/", true, di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
			dirl := diall(dipa+di.Name()+"/", dof)
			if dirl != nil {
				return dirl
			}
		} else {
			dorl := dof(dipa+di.Name(), false, di.Type()&os.ModeSymlink != 0, di)
			if dorl != nil {
				return dorl
			}
		}
	}
	return nil
}

func diaf(dipa s) (af []string) {
	diallfi(dipa, func(path string, islink bool, di fs.DirEntry) error {
		af = append(af, path)
		return nil
	})
	return af
}

// dir exist;
func die(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	} else {
		return fi.IsDir()
	}
}

// dir sub dirs
func disbd(dir string) (subdir []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if ent.IsDir() {
				subdir = append(subdir, dir+ent.Name()+"/")
			} else {
				if 0x8000000 == ent.Type() {
					if die(dir + ent.Name() + "/") {
						subdir = append(subdir, dir+ent.Name()+"/")
					}
				}
			}
		}
	} else {
		dpr(ene)
	}
	return subdir
}

// dir file names
func DirFileNames(dir string) (subfile []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() == false {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						subfile = append(subfile, dir+ent.Name())
					}
				} else {
					subfile = append(subfile, dir+ent.Name())
				}
			}
		}
	}
	return subfile
}

// dir all names
func DirNames(dir string) (subname []string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						subname = append(subname, dir+ent.Name())
					} else {
						subname = append(subname, dir+ent.Name()+"/")
					}
				} else {
					subname = append(subname, dir+ent.Name())
				}
			} else {
				subname = append(subname, dir+ent.Name()+"/")
			}
		}
	}
	return subname
}

// dir files
func DirChildFilePaths(dir string, files *[]string) {
	dir = distd(dir)
	en, ene := os.ReadDir(dir)
	if ene == nil {
		for _, ent := range en {
			if ent.Name() == "." || ent.Name() == ".." {
				continue
			}
			if !ent.IsDir() == false {
				if 0x8000000 == ent.Type() {
					if fie(dir + ent.Name()) {
						*files = append(*files, dir+ent.Name())
					}
				} else {
					DirChildFilePaths(dir+ent.Name(), files)
				}
			}
		}
	}
}

// dir node find file;
func dinff(dir s, name, rootname string) (fullpath s) {
	if dir == "" || dir == "." {
		dir = dicur()
	}
	if dir == "/" && runtime.GOOS == "windows" {
		cu := dicur()
		dir = cu[:sia(cu, "\\/")+1]
	}
	dinas := rss("[/\\\\]+", dir)
	rtdir := ""
	for i := len(dinas); i >= 0; i -= 1 {
		if fie(sjoin(dinas[:i], "/") + "/" + name) {
			return sjoin(dinas[:i], "/") + "/" + name
		}
		if rootname != "" && rootname == dinas[i-1] {
			rtdir = sjoin(dinas[:i], "/") + "/"
			break
		}
	}
	dpr("rtdir", rtdir, "name", name)
	filepath.Walk(rtdir, func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// dir node find ;
func dinrf(dir s, namerx, rootname string) (fullpath s) {
	if dir == "" || dir == "." {
		dir = dicur()
	}
	if dir == "/" && runtime.GOOS == "windows" {
		cu := dicur()
		dir = cu[:sia(cu, "\\/")+1]
	}
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	dinas := rss("[/\\\\]+", dir)
	for i := len(dinas) - 1; i >= 0; i -= 1 {
		fps := DirFileNames(sjoin(dinas[:i], "/") + "/")
		for _, fp := range fps {
			if namere.MatchString(fp) {
				return fp
			}
		}
		if rootname != "" && rootname == dinas[i] {
			break
		}
	}
	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if namere.MatchString(path) {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// dir env find name;
func diefn(name string) (fullpath s) {
	es := os.Environ()
	ss := rss("[/\\\\]+", dicur())
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]", aa)
		for _, pa := range pals {
			if pae(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env filter with regex;
func envflrx(namerx string) (fullpath s) {
	namere, er := regexp.Compile(namerx)
	if er != nil {
		return ""
	}
	es := os.Environ()
	ss := rss("[/\\\\]+", dicur())
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]", aa)
		for _, pa := range pals {
			fps := DirFileNames(pa)
			for _, fp := range fps {
				if namere.MatchString(fp) {
					return fp
				}
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if namere.MatchString(path) {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

// env find file;
func envflword(name string) (fullpath s) {
	es := os.Environ()
	ss := rss("[/\\\\]+", dicur())
	for i := len(ss) - 1; i >= 0; i -= 1 {
		es = append(es, sjoin(ss[:i], "/"))
	}
	for _, aa := range es {
		pals := rss("[:;]", aa)
		for _, pa := range pals {
			if fie(pa + "/" + name) {
				return pastd(pa + "/" + name)
			}
		}
	}
	es = es[:0]
	filepath.Walk(dicur(), func(path string, info fs.FileInfo, err error) error {
		if pana(path) == name {
			fullpath = path
			return e("found")
		}
		return nil
	})
	return fullpath
}

func fr(v any, pos int) (unichar rune, newppos int) {
	return FirstRune(v, pos)
}

// first unicode rune
func FirstRune(v any, pos int) (unichar rune, newppos int) {
	var data []byte
	switch v.(type) {
	case string:
		data = []byte(v.(string))
	case []byte:
		data = v.([]byte)
	default:
		panic("input data should be utf8 text")
	}
	utf8_byte_mask := int32(0x3f)
	datai := pos
	unicharoplen := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xC0) < 0x20 && pos+1 < len(data) && (data[pos+1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[pos+1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xE0) < 0x10 && pos+2 < len(data) && (data[pos+1]&0xc0) == 0x80 && (data[pos+2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[pos+1]) & utf8_byte_mask) << 6) | (int32(data[pos+2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, pos + unicharoplen
		} else if (lead-0xF0) < 0x08 && pos+3 < len(data) && (data[pos+1]&0xc0) == 0x80 && (data[pos+2]&0xc0) == 0x80 && (data[pos+3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[pos+1]) & utf8_byte_mask) << 12) | ((int32(data[pos+2]) & utf8_byte_mask) << 6) | (int32(data[pos+3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, pos + unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// bytes first unicode rune
func zfu(data []byte) (unichar rune, unicharoplen int) {
	utf8_byte_mask := int32(0x3f)
	datai := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// string first unicode rune
func sfu(data s) (unichar rune, unicharoplen int) {
	utf8_byte_mask := int32(0x3f)
	datai := 0
	for datai < len(data) {
		lead := data[datai]
		// 0xxxxxxx -> U+0000..U+007F
		if lead < 0x80 {
			unichar = int32(lead)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xC0) < 0x20 && len(data) >= 2 && (data[1]&0xc0) == 0x80 {
			// 110xxxxx -> U+0080..U+07FF
			unichar = ((int32(lead) & ^int32(0xC0)) << 6) | (int32(data[1]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xE0) < 0x10 && len(data) >= 3 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 {
			// 1110xxxx -> U+0800-U+FFFF
			unichar = ((int32(lead) & ^int32(0xE0)) << 12) | ((int32(data[1]) & utf8_byte_mask) << 6) | (int32(data[2]) & utf8_byte_mask)
			if unichar < 0x80 {
				unicharoplen = 1
			} else if unichar < 0x800 {
				unicharoplen = 2
			} else {
				unicharoplen = 3
			}
			return unichar, unicharoplen
		} else if (lead-0xF0) < 0x08 && len(data) >= 4 && (data[1]&0xc0) == 0x80 && (data[2]&0xc0) == 0x80 && (data[3]&0xc0) == 0x80 {
			// 11110xxx -> U+10000..U+10FFFF
			unichar = ((int32(lead) & ^int32(0xF0)) << 18) | ((int32(data[1]) & utf8_byte_mask) << 12) | ((int32(data[2]) & utf8_byte_mask) << 6) | (int32(data[3]) & utf8_byte_mask)
			unicharoplen = 4
			return unichar, unicharoplen
		} else {
			// 10xxxxxx or 11111xxx -> invalid
			datai += 1
			return 0, 0
		}
	}
	return 0, 0
}

// etymon map
var etymonm *bytemap[int16]

// load etymon map
func loadetymonm() *bytemap[int16] {
	if etymonm == nil {
		etymonm = newbytemap[int16]()
		pa := envflfi("walog_wdm_etymons.txt")
		ctt := fir(pa)
		lis := strings.Split(string(ctt), "\n")
		for _, li := range lis {
			li = strings.Trim(li, " \r\n\t ")
			if li == "" {
				continue
			}
			tbs := ssp(li, "\t")
			if len(tbs) == 1 {
				etymonm.Put([]byte(tbs[0]), 0)
			} else {
				etymonm.Put([]byte(tbs[0]), sd2(tbs[1]))
			}
		}
	}
	return etymonm
}

// word map
var wordm *bytemap[string]

func loadwordm() *bytemap[string] {
	if wordm == nil {
		wordm = newbytemap[string]()
		words := deflate(wordsz, nil)
		lis := strings.Split(string(words), "\n")
		for _, li := range lis {
			li = strings.Trim(li, " \r\n\t ")
			if li == "" {
				continue
			}
			tbs := ssp(li, "\t")
			if len(tbs) == 1 {
				wordm.Put([]byte(tbs[0]), "")
			} else {
				wordm.Put([]byte(tbs[0]), tbs[1])
			}
		}
	}
	return wordm
}

// text split to word chain;nil have error;
func txt2wdls(text []byte) (wds []U1) {
	i := 0
	for i < len(text) {
		pit := wordm.Prematch(text[i:])
		curks := []s{}
		for pit.Next() {
			k := pit.Key()
			curks = append(curks, s(k))
		}
		if len(curks) > 0 {
			curk := curks[rand.Intn(len(curks))]
			wds = append(wds, U1(curk))
			i += len(curk)
		} else {
			uc, ucl := zfu(text[i:])
			if ucl > 0 {
				wds = append(wds, U1(s([]rune{uc})))
				i += ucl
			} else {
				return nil
			}
		}
	}
	return wds
}

// text to word map
func txt2wordm(text string) (oa map[s]bool) {
	if wordm == nil {
		loadwordm()
	}
	bEnLeterLowUpperSep := false
	rl := make(map[string]bool, 0)
	txtls := cnenptre.Split(text, -1)
	for _, txt := range txtls {
		txtu := []rune(txt)
		tseg := []rune{}
		preid := -1
		for ti := 0; ti < len(txtu); ti += 1 {
			tv := txtu[ti]
			if tv == '\x00' {
				continue
			}
			if tv == '-' {
				if len(tseg) > 0 {
					dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
					tseg = tseg[:0]
				}
				if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
					if ti-1 >= 0 && unicode.IsNumber(txtu[ti-1]) {

					} else {
						preid = 1
						tseg = append(tseg, tv)
					}
				}
			} else if tv == '.' {
				if preid == 1 {
					if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
						tseg = append(tseg, tv)
					} else {
						if len(tseg) > 0 {
							dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
							tseg = tseg[:0]
						}
					}
				} else {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
			} else if unicode.IsNumber(tv) {
				if preid != 1 {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 1
				tseg = append(tseg, tv)
			} else if unicode.IsLower(tv) || unicode.IsUpper(tv) {
				if preid != 2 {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 2
				tseg = append(tseg, tv)
				if len(tseg) == 1 {
					if unicode.IsUpper(tv) {
						hasnum := false
						var ti2 int
						for ti2 = ti + 1; ti2 < len(txtu); {
							if unicode.IsUpper(txtu[ti2]) {
								ti2 += 1
							} else if unicode.IsNumber(txtu[ti2]) {
								ti2 += 1
								hasnum = true
							} else {
								break
							}
						}
						if hasnum {
							if ti2 == len(txtu) || ti2 < len(txtu) && !unicode.IsLower(txtu[ti2]) {
								tseg = append(tseg, txtu[ti+1:ti2]...)
								rl[string(tseg)] = true
								tseg = tseg[:0]
								ti = ti2
							}
						}
					}
				}
			} else {
				if preid != 3 {
					if len(tseg) > 0 {
						dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 3
				tseg = append(tseg, tv)
			}
		}
		if len(tseg) > 0 {
			dealcombiwords(preid, tseg, rl, bEnLeterLowUpperSep)
		}
	}
	return rl
}

// deal combi word seporate;
func dealcombiwords(tid int, tseg []rune, rl map[string]bool, bEnLeterLowUpperSep bool) error {
	switch tid {
	case 1:
		rl[string(tseg)] = true
	case 2:
		//大写开头词，连续大写词分离，第一个是连续小写词分离
		i := 0
		baddwordd := false
	doagain:
		for i < len(tseg) && bEnLeterLowUpperSep {
			if i == 0 {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					rl[strings.ToLower(string(kk))] = true
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						rl[strings.ToLower(string(kk[:len(kk)-1]))] = true
						baddwordd = true
						i -= 1
					} else {
						rl[strings.ToLower(string(kk))] = true
						baddwordd = true
					}
					goto doagain
				}
			} else {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					rl[strings.ToLower(string(kk))] = true
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						rl[strings.ToLower(string(kk[:len(kk)-1]))] = true
						baddwordd = true
						i -= 1
					} else {
						rl[strings.ToLower(string(kk))] = true
						baddwordd = true
					}
					goto doagain
				}
			}
		}
		if baddwordd == false {
			if len(tseg) <= 256 {
				rl[strings.ToLower(string(tseg))] = true
			} else {
				rl[strings.ToLower(string(tseg))[:256]] = true
			}
		}
	case 3:
		text := []byte(string(tseg))
		i := 0
		for i < len(text) {
			pit := wordm.Prematch(text[i:])
			curks := []s{}
			for pit.Next() {
				k := pit.Key()
				curks = append(curks, s(k))
			}
			if len(curks) > 0 {
				curk := curks[rand.Intn(len(curks))]
				rl[string(curk)] = true
				i += len(curk)
			} else {
				uc, ucl := zfu(text[i:])
				if ucl > 0 {
					rl[s([]rune{uc})] = true
					i += ucl
				} else {
					return e("text s ot utf8 charset")
				}
			}
		}
	}
	return nil
}

// indexer algorthm
type Indexer[T any] interface {
	Get(key s) Idser                                //Get key Idser
	Getc(key s, val f8) Idser                       //Get key value combine key Idser
	GetRng(key s, min float64, max float64) []Idser //Get key value range combine key Idser
	GetOr(key ...s) Idser                           //Get keys or Idser
	NewIter() Iter[T]
}

// Idser can append prefind nextfind
type Idser interface {
	Append(id uint64) error
	SeekFront() bool
	SeekEnd() bool
	Prefind(id uint64) uint64
	Nextfind(id uint64) uint64
}

func index[T any](ir Indexer[T], id uint64, words ...string) (er error) {
	for _, wd := range words {
		eqp := si(wd, "=")
		if eqp != -1 {
			w := wd[:eqp]
			v := wd[eqp+1:]
			er = ir.Get(w).Append(id)
			if er != nil {
				break
			}
			er = ir.Get(v).Append(id)
			if er != nil {
				break
			}
			er = ir.Getc(w, sf(v)).Append(id)
			if er != nil {
				break
			}
		} else {
			er = ir.Get(wd).Append(id)
			if er != nil {
				break
			}
		}
	}
	return er
}

type Iter[T any] interface {
	AddAnd(...Idser) bool
	AddNot(...Idser) bool
	Next() bool
	Key() s
	Value() T
}

func indexfind[T any](ir Indexer[T], words ...string) (it Iter[T]) {
	/*
		支持：
			dd ee dd qq|ww -word3 a>7 b<9 4>d 99<tt 3<c<9 -33>e>22
	*/
	it = ir.NewIter()
	for _, wd := range words {
		if len(wd) > 0 {
			var kna, vmax, vmin string
			if wd[0] == '-' {
				wd = wd[1:]
				if strings.Index(wd, "<") != -1 {
					cs := strings.Split(wd, "<")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[0]
						kna = cs[1]
						vmax = cs[2]
					}
					it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, ">") != -1 {
					cs := strings.Split(wd, ">")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
						} else {
							kna = cs[1]
							vmax = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[2]
						kna = cs[1]
						vmax = cs[0]
					}
					it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, "=") != -1 {
					cs := strings.Split(wd, "=")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
							vmax = cs[0]
						}
						it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
					} else if len(cs) == 3 {
						if cs[1] == "" {
							if isns(cs[2]) {
								kna = cs[0]
								vmin = cs[2]
								vmax = cs[2]
							} else {
								kna = cs[2]
								vmin = cs[0]
								vmax = cs[0]
							}
							it.AddNot(ir.GetRng(kna, sf(vmin), sf(vmax))...)
						}
					}
				} else if strings.Index(wd, "|") != -1 {
					cs := strings.Split(wd, "|")
					it.AddNot(ir.GetOr(cs...))
				} else {
					it.AddNot(ir.Get(wd))
				}
			} else {
				if strings.Index(wd, "<") != -1 {
					cs := strings.Split(wd, "<")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[0]
						kna = cs[1]
						vmax = cs[2]
					}
					it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, ">") != -1 {
					cs := strings.Split(wd, ">")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
						} else {
							kna = cs[1]
							vmax = cs[0]
						}
					} else if len(cs) == 3 {
						vmin = cs[2]
						kna = cs[1]
						vmax = cs[0]
					}
					it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
				} else if strings.Index(wd, "=") != -1 {
					cs := strings.Split(wd, "=")
					if len(cs) == 2 {
						if isns(cs[1]) {
							kna = cs[0]
							vmin = cs[1]
							vmax = cs[1]
						} else {
							kna = cs[1]
							vmin = cs[0]
							vmax = cs[0]
						}
						it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
					} else if len(cs) == 3 {
						if cs[1] == "" {
							if isns(cs[2]) {
								kna = cs[0]
								vmin = cs[2]
								vmax = cs[2]
							} else {
								kna = cs[2]
								vmin = cs[0]
								vmax = cs[0]
							}
							it.AddAnd(ir.GetRng(kna, sf(vmin), sf(vmax))...)
						}
					}
				} else if strings.Index(wd, "|") != -1 {
					cs := strings.Split(wd, "|")
					it.AddAnd(ir.GetOr(cs...))
				} else {
					it.AddAnd(ir.Get(wd))
				}
			}
		}
	}
	return it
}

// any to hex
func he(a any) string {
	switch v := a.(type) {
	case int8:
		return fmt.Sprintf("%x", uint8(v))
	case int16:
		return fmt.Sprintf("%x", uint16(v))
	case int32:
		return fmt.Sprintf("%x", uint32(v))
	case int64:
		return fmt.Sprintf("%x", uint64(v))
	case int:
		return fmt.Sprintf("%x", uint(v))
	case uint8, uint16, uint32, uint64, uint:
		return fmt.Sprintf("%x", v)
	case float64:
		return fmt.Sprintf("%x", math.Float64bits(v))
	case float32:
		return fmt.Sprintf("%x", math.Float32bits(v))
	case s:
		return hex.EncodeToString(U1(v))
	case U1:
		return hex.EncodeToString(U1(v))
	default:
		E("uknown type:", tn(v))
	}
	return ""
}

// os.args have
func agh(a s) bool {
	for i := 1; i < len(os.Args); i += 1 {
		if os.Args[i] == a || os.Args[i] == "-"+a || os.Args[i] == "--"+a {
			return true
		}
	}
	return false
}

// os.args key= value
func agv(k s) s {
	for i := 1; i < len(os.Args); i += 1 {
		if shp(os.Args[i], k+"=") {
			return os.Args[i][len(k+"="):]
		}
	}
	return ""
}

// os.args key= all value
func agvs(k s) (av []s) {
	for i := 1; i < len(os.Args); i += 1 {
		if shp(os.Args[i], k+"=") {
			av = append(av, os.Args[i][len(k+"="):])
		}
	}
	return av
}

// author:wlb github/runsys email:iwlb@outlook.com create at:20250620T151011
// binary tree implement.
type btree[T any] struct {
	v     T
	left  *btree[T]
	right *btree[T]
}

func (bt *btree[T]) put(acmp func(a, b T) int, v T) bool {
	cur := bt
	for {
		cmprl := acmp(cur.v, v)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				cur.right = &btree[T]{v: v}
				return true
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				cur.left = &btree[T]{v: v}
				return true
			}
		} else {
			cur.v = v
			return true
		}
	}
	return false
}

func (bt *btree[T]) get(acmp func(a, b T) int, fd T) (nd *btree[T]) {
	if bt == nil {
		return nd
	}
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				return nd
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				return nd
			}
		} else {
			return cur
		}
	}
	return nd
}

// return new root node;
func (bt *btree[T]) del(acmp func(a, b T) int, fd T) (rt *btree[T]) {
	if bt == nil {
		return nil
	}
	var cpl, cpr *btree[T]
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cpl = nil
				cpr = cur
				cur = cur.right
			} else {
				return bt
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cpl = cur
				cpr = nil
				cur = cur.left
			} else {
				return bt
			}
		} else {
			if cur.left == nil && cur.right != nil {
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return cur.right
				}
			} else if cur.left != nil && cur.right == nil {
				if cpl != nil {
					cpl.left = cur.left
				} else if cpr != nil {
					cpr.right = cur.left
				} else {
					return cur.left
				}
			} else if cur.left == nil && cur.right == nil {
				if cpl != nil {
					cpl.left = nil
				} else if cpr != nil {
					cpr.right = nil
				} else {
					return nil
				}
			} else {
				cu := cur.left
				for cu.right != nil {
					cu = cu.right
				}
				cu.right = cur.right.left
				cur.right.left = cur.left
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return cur.right
				}
			}
			return bt
		}
	}
	return bt
}

type btiter[T any] struct {
	bc   []*btree[T] //btree chain
	cur  *btree[T]
	fd   T
	acmp func(a, b T) int
}

func newbtiter[T any](bc []*btree[T], fd T, acmp func(a, b T) int) (bi *btiter[T]) {
	bi = &btiter[T]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btiter[T]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) < 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].right == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].right != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].right
		bi.bc = append(bi.bc, cu)
		for cu.left != nil {
			bi.bc = append(bi.bc, cu.left)
			cu = cu.left
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btiter[T]) key() (v *btree[T]) {
	return bi.cur
}

// if fd==root btiterator all;
func (bt *btree[T]) newiter(acmp func(a, b T) int, fd T) (bi *btiter[T]) {
	cur := bt
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				break
			}
		} else {
			break
		}
	}
	cu := cur
	bc := []*btree[T]{}
	bc = append(bc, cu)
	for cu.left != nil {
		bc = append(bc, cu.left)
		cu = cu.left
	}
	return newbtiter(bc, fd, acmp)
}

// btree back iterrator
type btbiter[T any] struct {
	bc   []*btree[T] //btree chain
	cur  *btree[T]
	fd   T
	acmp func(a, b T) int
}

func newbtbiter[T any](bc []*btree[T], fd T, acmp func(a, b T) int) (bi *btbiter[T]) {
	bi = &btbiter[T]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btbiter[T]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) > 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].left == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].left != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].left
		bi.bc = append(bi.bc, cu)
		for cu.right != nil {
			bi.bc = append(bi.bc, cu.right)
			cu = cu.right
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btbiter[T]) key() (v *btree[T]) {
	return bi.cur
}

// back iter
func (bt *btree[T]) newbiter(acmp func(a, b T) int, fd T) (bi *btbiter[T]) {
	cur := bt
	bc := []*btree[T]{}
	bc = append(bc, cur)
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
				bc = append(bc, cur)
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
				bc = append(bc, cur)
			} else {
				break
			}
		} else {
			break
		}
	}
	return newbtbiter(bc, fd, acmp)
}

// btree key value implement.
type btkv[T, D any] struct {
	v     T
	d     D
	left  *btkv[T, D]
	right *btkv[T, D]
}

func (bt *btkv[T, D]) put(acmp func(a, b T) int, key T, val D) bool {
	cur := bt
	for {
		cmprl := acmp(cur.v, key)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				cur.right = &btkv[T, D]{v: key, d: val}
				return true
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				cur.left = &btkv[T, D]{v: key, d: val}
				return true
			}
		} else {
			cur.v = key
			cur.d = val
			return true
		}
	}
	return false
}
func (bt *btkv[T, D]) mget(acmp func(a, b T) int, fd T) (d D) { //must get
	val, _ := bt.get(acmp, fd)
	return val
}
func (bt *btkv[T, D]) get(acmp func(a, b T) int, fd T) (d D, ok bool) {
	if bt == nil {
		return d, false
	}
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				return d, false
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				return d, false
			}
		} else {
			return cur.d, true
		}
	}
	return d, false
}

// return new root node;
func (bt *btkv[T, D]) del(acmp func(a, b T) int, fd T) (rl bool) {
	if bt == nil {
		return false
	}
	var cpl, cpr *btkv[T, D]
	cur := bt
	for {
		cmprl := acmp(cur.v, fd)
		if cmprl < 0 {
			if cur.right != nil {
				cpl = nil
				cpr = cur
				cur = cur.right
			} else {
				return false
			}
		} else if cmprl > 0 {
			if cur.left != nil {
				cpl = cur
				cpr = nil
				cur = cur.left
			} else {
				return false
			}
		} else {
			if cur.left == nil && cur.right != nil {
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return false
				}
			} else if cur.left != nil && cur.right == nil {
				if cpl != nil {
					cpl.left = cur.left
				} else if cpr != nil {
					cpr.right = cur.left
				} else {
					return false
				}
			} else if cur.left == nil && cur.right == nil {
				if cpl != nil {
					cpl.left = nil
				} else if cpr != nil {
					cpr.right = nil
				} else {
					return false
				}
			} else {
				cu := cur.left
				for cu.right != nil {
					cu = cu.right
				}
				cu.right = cur.right.left
				cur.right.left = cur.left
				if cpl != nil {
					cpl.left = cur.right
				} else if cpr != nil {
					cpr.right = cur.right
				} else {
					return true
				}
			}
			return false
		}
	}
	return false
}

type btkviter[T, D any] struct {
	bc   []*btkv[T, D] //btkv chain
	cur  *btkv[T, D]
	fd   T
	acmp func(a, b T) int
}

func newbtkviter[T, D any](bc []*btkv[T, D], fd T, acmp func(a, b T) int) (bi *btkviter[T, D]) {
	bi = &btkviter[T, D]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btkviter[T, D]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) < 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].right == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].right != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].right
		bi.bc = append(bi.bc, cu)
		for cu.left != nil {
			bi.bc = append(bi.bc, cu.left)
			cu = cu.left
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btkviter[T, D]) key() (t T) {
	return bi.cur.v
}

func (bi *btkviter[T, D]) val() (d D) {
	return bi.cur.d
}

// if fd==root btkviterator all;
func (bt *btkv[T, D]) newiter(acmp func(a, b T) int, fd T) (bi *btkviter[T, D]) {
	cur := bt
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
			} else {
				break
			}
		} else {
			break
		}
	}
	cu := cur
	bc := []*btkv[T, D]{}
	bc = append(bc, cu)
	for cu.left != nil {
		bc = append(bc, cu.left)
		cu = cu.left
	}
	return newbtkviter(bc, fd, acmp)
}

// btkv back iterrator
type btkvbiter[T, D any] struct {
	bc   []*btkv[T, D] //btkv chain
	cur  *btkv[T, D]
	fd   T
	acmp func(a, b T) int
}

func newbtkvbiter[T, D any](bc []*btkv[T, D], fd T, acmp func(a, b T) int) (bi *btkvbiter[T, D]) {
	bi = &btkvbiter[T, D]{bc: bc, fd: fd, acmp: acmp}
	return bi
}

func (bi *btkvbiter[T, D]) next() bool {
	if len(bi.bc) == 0 {
		return false
	}
	if bi.acmp(bi.bc[len(bi.bc)-1].v, bi.fd) > 0 {
		return false
	}
	bi.cur = bi.bc[len(bi.bc)-1]
	if bi.bc[len(bi.bc)-1].left == nil {
		bi.bc = bi.bc[:len(bi.bc)-1]
		return true
	} else if bi.bc[len(bi.bc)-1].left != nil {
		n := len(bi.bc)
		cu := bi.bc[len(bi.bc)-1].left
		bi.bc = append(bi.bc, cu)
		for cu.right != nil {
			bi.bc = append(bi.bc, cu.right)
			cu = cu.right
		}
		bi.bc = append(bi.bc[:n-1], bi.bc[n:]...)
		return true
	}
	return false
}

func (bi *btkvbiter[T, D]) key() (t T) {
	return bi.cur.v
}
func (bi *btkvbiter[T, D]) val() (d D) {
	return bi.cur.d
}

// back iter
func (bt *btkv[T, D]) newbiter(acmp func(a, b T) int, fd T) (bi *btkvbiter[T, D]) {
	cur := bt
	bc := []*btkv[T, D]{}
	bc = append(bc, cur)
	for cur != nil {
		cr := acmp(cur.v, fd)
		if cr < 0 {
			if cur.right != nil {
				cur = cur.right
				bc = append(bc, cur)
			} else {
				break
			}
		} else if cr > 0 {
			if cur.left != nil {
				cur = cur.left
				bc = append(bc, cur)
			} else {
				break
			}
		} else {
			break
		}
	}
	return newbtkvbiter(bc, fd, acmp)
}

//btree key value end

func g0(as ...any) (r any) {
	return as[0]
}
func g1(as ...any) (r any) {
	return as[1]
}
func g2(as ...any) (r any) {
	return as[2]
}
func g3(as ...any) (r any) {
	return as[3]
}

func g4(as ...any) (r any) {
	return as[4]
}
func g5(as ...any) (r any) {
	return as[5]
}

func g0s(as ...any) (r s) {
	return as[0].(s)
}
func g1s(as ...any) (r s) {
	return as[1].(s)
}
func g2s(as ...any) (r s) {
	return as[2].(s)
}
func g3s(as ...any) (r s) {
	return as[3].(s)
}

func g4s(as ...any) (r s) {
	return as[4].(s)
}
func g5s(as ...any) (r s) {
	return as[5].(s)
}

func g0z(as ...any) (r U1) {
	return as[0].(U1)
}
func g1z(as ...any) (r U1) {
	return as[1].(U1)
}
func g2z(as ...any) (r U1) {
	return as[2].(U1)
}
func g3z(as ...any) (r U1) {
	return as[3].(U1)
}

func g4z(as ...any) (r U1) {
	return as[4].(U1)
}
func g5z(as ...any) (r U1) {
	return as[5].(U1)
}

func g0I(as ...any) (r I) {
	return as[0].(I)
}

func g1I(as ...any) (r I) {
	return as[1].(I)
}
func g2I(as ...any) (r I) {
	return as[2].(I)
}
func g3I(as ...any) (r I) {
	return as[3].(I)
}

func g4I(as ...any) (r I) {
	return as[4].(I)
}
func g5I(as ...any) (r I) {
	return as[5].(I)
}

func g0U(as ...any) (r U) {
	return as[0].(U)
}
func g1U(as ...any) (r U) {
	return as[1].(U)
}
func g2U(as ...any) (r U) {
	return as[2].(U)
}
func g3U(as ...any) (r U) {
	return as[3].(U)
}

func g4U(as ...any) (r U) {
	return as[4].(U)
}
func g5U(as ...any) (r U) {
	return as[5].(U)
}

func g0d(as ...any) (r i8) {
	return as[0].(i8)
}
func g1d(as ...any) (r i8) {
	return as[1].(i8)
}
func g2d(as ...any) (r i8) {
	return as[2].(i8)
}
func g3d(as ...any) (r i8) {
	return as[3].(i8)
}
func g4d(as ...any) (r i8) {
	return as[4].(i8)
}
func g5d(as ...any) (r i8) {
	return as[5].(i8)
}

func g0d4(as ...any) (r i4) {
	return as[0].(i4)
}
func g1d4(as ...any) (r i4) {
	return as[1].(i4)
}
func g2d4(as ...any) (r i4) {
	return as[2].(i4)
}
func g3d4(as ...any) (r i4) {
	return as[3].(i4)
}
func g4d4(as ...any) (r i4) {
	return as[4].(i4)
}
func g5d4(as ...any) (r i4) {
	return as[5].(i4)
}

func g0d2(as ...any) (r i2) {
	return as[0].(i2)
}
func g1d2(as ...any) (r i2) {
	return as[1].(i2)
}
func g2d2(as ...any) (r i2) {
	return as[2].(i2)
}
func g3d2(as ...any) (r i2) {
	return as[3].(i2)
}
func g4d2(as ...any) (r i2) {
	return as[4].(i2)
}
func g5d2(as ...any) (r i2) {
	return as[5].(i2)
}

func g0dd(as ...any) (r i1) {
	return as[0].(i1)
}
func g1dd(as ...any) (r i1) {
	return as[1].(i1)
}
func g2dd(as ...any) (r i1) {
	return as[2].(i1)
}
func g3dd(as ...any) (r i1) {
	return as[3].(i1)
}
func g4dd(as ...any) (r i1) {
	return as[4].(i1)
}
func g5dd(as ...any) (r i1) {
	return as[5].(i1)
}

func g0u(as ...any) (r u8) {
	return as[0].(u8)
}
func g1u(as ...any) (r u8) {
	return as[1].(u8)
}
func g2u(as ...any) (r u8) {
	return as[2].(u8)
}
func g3u(as ...any) (r u8) {
	return as[3].(u8)
}
func g4u(as ...any) (r u8) {
	return as[4].(u8)
}
func g5u(as ...any) (r u8) {
	return as[5].(u8)
}

func g0u4(as ...any) (r u4) {
	return as[0].(u4)
}
func g1u4(as ...any) (r u4) {
	return as[1].(u4)
}
func g2u4(as ...any) (r u4) {
	return as[2].(u4)
}
func g3u4(as ...any) (r u4) {
	return as[3].(u4)
}
func g4u4(as ...any) (r u4) {
	return as[4].(u4)
}
func g5u4(as ...any) (r u4) {
	return as[5].(u4)
}

func g0u2(as ...any) (r u2) {
	return as[0].(u2)
}
func g1u2(as ...any) (r u2) {
	return as[1].(u2)
}
func g2u2(as ...any) (r u2) {
	return as[2].(u2)
}
func g3u2(as ...any) (r u2) {
	return as[3].(u2)
}
func g4u2(as ...any) (r u2) {
	return as[4].(u2)
}
func g5u2(as ...any) (r u2) {
	return as[5].(u2)
}

func g0uu(as ...any) (r u1) {
	return as[0].(u1)
}
func g1uu(as ...any) (r u1) {
	return as[1].(u1)
}
func g2uu(as ...any) (r u1) {
	return as[2].(u1)
}
func g3uu(as ...any) (r u1) {
	return as[3].(u1)
}
func g4uu(as ...any) (r u1) {
	return as[4].(u1)
}
func g5uu(as ...any) (r u1) {
	return as[5].(u1)
}

func g0b(as ...any) (r bool) {
	return as[0].(bool)
}
func g1b(as ...any) (r bool) {
	return as[1].(bool)
}
func g2b(as ...any) (r bool) {
	return as[2].(bool)
}
func g3b(as ...any) (r bool) {
	return as[3].(bool)
}

func g4b(as ...any) (r bool) {
	return as[4].(bool)
}
func g5b(as ...any) (r bool) {
	return as[5].(bool)
}

//需要一个有时间,有空间,有关系链接, 食物时间线的一个数据库;

// wmap word map key value;
type word string

func w1clo(ws []word) (r []word) {
	for _, w := range ws {
		r = append(r, w)
	}
	return r
}

// word map;
type wmap[V any] struct {
	Root *btree[*wmitem[V]]
}

type wmitem[V any] struct {
	ek []word
	v  V
	bv bool
	i  *btree[*wmitem[V]] //children
}

func wmitemcmp[V any](a, b *wmitem[V]) int {
	if a.ek[0] < b.ek[0] {
		return -1
	} else if a.ek[0] > b.ek[0] {
		return 1
	} else {
		return 0
	}
}

func newwmap[V any]() *wmap[V] {
	w := &wmap[V]{}
	return w
}

func (w *wmap[V]) put(kb []word, val V) (er error) {
	if len(kb) == 0 {
		return errors.New("key empty error")
	}
	if w.Root == nil {
		w.Root = &btree[*wmitem[V]]{v: &wmitem[V]{ek: kb, v: val, bv: true, i: nil}}
		return nil
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			cur.put(wmitemcmp, &wmitem[V]{ek: w1clo(ke), v: val, bv: true, i: nil})
			return nil
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return er
}

func (w *wmap[V]) get(kb []word) (v *btree[*wmitem[V]]) {
	if len(kb) == 0 {
		return nil
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return nil
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return cur
}

func (w *wmap[V]) del(kb []word) error {
	if len(kb) == 0 {
		return nil
	}
	var cp *btree[*wmitem[V]]
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return nil
		} else {
			cp = cur
			cur = i
			ke = ke[1:]
		}
	}
	if cp == nil || cur.v.i != nil {
		cur.v.bv = false
		var v V
		cur.v.v = v
		return nil
	} else {
		w.Root = cp.del(wmitemcmp, &wmitem[V]{ek: ke})
		return nil
	}
}

// max match
func (w *wmap[V]) maxma(kb []word) (ma *btree[*wmitem[V]], wrem []word) {
	if len(kb) == 0 {
		return nil, kb
	}
	cur := w.Root
	ke := kb
	for len(ke) > 0 {
		i := cur.get(wmitemcmp, &wmitem[V]{ek: ke[:1]})
		if i == nil {
			return cur, ke
		} else {
			cur = i
			ke = ke[1:]
		}
	}
	return cur, []word{}
}

func (w *wmap[V]) rng(itf func(k []word, v V) bool) int {
	return w.rngc([]word{}, w.Root, itf)
}

// rng  child function;
func (w *wmap[V]) rngc(ws []word, bt *btree[*wmitem[V]], itf func(k []word, v V) bool) int {
	it := bt.newiter(wmitemcmp, nil)
	for it.next() {
		n := len(ws)
		ws = append(ws, it.key().v.ek...)
		if it.key().v.bv {
			itf(ws, it.key().v.v)
		}
		if it.key().v.i != nil {
			rl := w.rngc(ws, it.key().v.i, itf)
			if rl != 0 {
				return rl
			}
		}
		ws = ws[:n]
	}
	return 0
}

// range  beggin from back;
func (w *wmap[V]) rngb(itf func(k []word, v V) bool) int {
	return w.rngbc([]word{}, w.Root, itf)
}

// rngb  child function;
func (w *wmap[V]) rngbc(ws []word, bt *btree[*wmitem[V]], itf func(k []word, v V) bool) int {
	it := bt.newbiter(wmitemcmp, nil)
	for it.next() {
		n := len(ws)
		ws = append(ws, it.key().v.ek...)
		if it.key().v.i != nil {
			rl := w.rngbc(ws, it.key().v.i, itf)
			if rl != 0 {
				return rl
			}
		}
		if it.key().v.bv {
			itf(ws, it.key().v.v)
		}
		ws = ws[:n]
	}
	return 0
}

func (w *wmap[V]) clear() {
	w.Root = nil
}

// type name
func tn(v any) s {
	if v != nil {
		return reflect.TypeOf(v).String()
	} else {
		return "nil"
	}
}

// type string after 1 dot;
func tsa1(v any) s {
	if v != nil {
		str := reflect.TypeOf(v).String()
		p := strings.Index(str, ".")
		if p == -1 {
			return ""
		} else {
			return str[p+1:]
		}
	} else {
		return "nil"
	}
}

// type string after n dot;
func tsa(v any, n int) s {
	if v != nil {
		str := reflect.TypeOf(v).String()
		tys := strings.Split(str, ".")
		if n < len(tys) {
			return sjoin(tys[n:], ".")
		} else {
			return ""
		}
	} else {
		return "nil"
	}
}

// value type string no first
func tps(v any) s {
	if v != nil {
		tstr := reflect.TypeOf(v).String()
		p := strings.Index(tstr, ".")
		if p == -1 {
			return tstr
		} else {
			return tstr[p+1:]
		}
	} else {
		return "nil"
	}
}

// type print
func tp(v any) {
	if v != nil {
		dpr("type", reflect.TypeOf(v).String())
	} else {
		dpr("type nil")
	}
}

// type print error
func tpe(v any) {
	if v != nil {
		dpr("error type", reflect.TypeOf(v).String())
	} else {
		dpr("error type nil")
	}
}

// app funcs
// app dir
func apdi() string {
	appdir, _ := filepath.Abs(filepath.Dir(os.Args[0]))
	appdir = strings.Replace(appdir, "\\", "/", -1)
	if appdir[len(appdir)-1] != '/' {
		appdir += "/"
	}
	return appdir
}

// compare any
func acmp(a, b any) int {
	var s1, s2 s
	switch v := a.(type) {
	case s:
		s1 = v
	case U1:
		s1 = s(v)
	case bool:
		s1 = Bas(v)
	case int8:
		s1 = dds(v)
	case int16:
		s1 = d2s(v)
	case int32:
		s1 = d4s(v)
	case int64:
		s1 = ds(v)
	case int:
		s1 = Is(v)
	case uint8:
		s1 = uus(v)
	case uint16:
		s1 = u2s(v)
	case uint32:
		s1 = u4s(v)
	case uint64:
		s1 = us(v)
	case uint:
		s1 = Us(v)
	case []string:
		s1 = sjoin(v, "\n")
	case []U1:
		s1 = s(bytes.Join(v, U1("\n")))
	default:
		E("type error", tn(a), a)
	}

	switch v := b.(type) {
	case s:
		s2 = v
	case U1:
		s2 = s(v)
	case bool:
		s2 = Bas(v)
	case int8:
		s2 = dds(v)
	case int16:
		s2 = d2s(v)
	case int32:
		s2 = d4s(v)
	case int64:
		s2 = ds(v)
	case int:
		s2 = Is(v)
	case uint8:
		s2 = uus(v)
	case uint16:
		s2 = u2s(v)
	case uint32:
		s2 = u4s(v)
	case uint64:
		s2 = us(v)
	case uint:
		s2 = Us(v)
	case []string:
		s2 = sjoin(v, "\n")
	case []U1:
		s2 = s(bytes.Join(v, U1("\n")))
	default:
		E("type error", tn(a), a)
	}
	return strings.Compare(s1, s2)
}

func sleep(ns int64) {
	time.Sleep(time.Duration(ns))
}

// parenthesis
func paren(v s) s {
	if v != "" {
		return "(" + v + ")"
	} else {
		return ""
	}
}

// brack
func brack(v s) s {
	if v != "" {
		return "[" + v + "]"
	} else {
		return ""
	}
}

// brace
func brace(v s) s {
	if v != "" {
		return "{" + v + "}"
	} else {
		return ""
	}
}

type CodeChar = byte

// suport go code;
func code2lines(src []CodeChar) (ls [][]byte, er error) {
	p := 0
	pp := 0
	mustlfend := isSemicolonHeadSentence(src, p)
	for p < len(src) {
		var er error
		switch src[p] {
		case '(':
			p += 1
			p, er = zuntil(src, p, ")")
		case '[':
			p += 1
			p, er = zuntil(src, p, "]")
		case '{':
			p += 1
			p, er = zuntil(src, p, "}")
		case '\'':
			p += 1
			p, er = zuntil(src, p, "'")
		case '"':
			p += 1
			p, er = zuntil(src, p, "\"")
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			p += 1
			switch src[p] {
			case 'x':
				p += 3
			case 'u':
				p += 9
			case 't':
				p += 1
			case 'r':
				p += 1
			case 'n':
				p += 1
			case '\'':
				p += 1
			case '"':
				p += 1
			case '\\':
				p += 1
			case 'd': //regex \d
				p += 1
			case 's': //regex \s
				p += 1
			case 'p': //regex \p{HAN} \p{PUNCT}
				p += 1
			default:
				return nil, errors.New("unescape error at:" + Is(p))
			}
		case '\r', '\n':
			ls = append(ls, src[pp:p])
			for src[p] == '\r' || src[p] == '\n' || src[p] == ' ' || src[p] == '\t' {
				p += 1
			}
			mustlfend = isSemicolonHeadSentence(src, p)
			pp = p
		case ';':
			if mustlfend == false {
				ls = append(ls, src[pp:p])
				p += 1
				mustlfend = isSemicolonHeadSentence(src, p)
				pp = p
			} else {
				p += 1
			}
		default:
			p += 1
		}
		if er != nil {
			return nil, er
		}
	}
	if pp < len(src) {
		ls = append(ls, src[pp:])
	}
	return
}

func codeTrimSpace(code []CodeChar) (co []CodeChar) {
	var p int
	for p < len(code) {
		if code[p] == ' ' || code[p] == '\t' || code[p] == '\r' || code[p] == '\n' {
			p += 1
		} else {
			break
		}
	}
	var p1 = len(code) - 1
	for p1 >= 0 {
		if code[p1] == ' ' || code[p1] == '\t' || code[p1] == '\r' || code[p1] == '\n' {
			p1 -= 1
		} else {
			break
		}
	}
	return code[p : p1+1]
}

func isSemicolonHeadSentence(src []CodeChar, p int) (b bool) {
	i := bytes.IndexAny(src[p:], " \t\r\n")
	if i != -1 {
		v := s(src[p : p+i])
		switch v {
		case "if", "for":
			return true
		}
	}
	return false
}

// 直到找到字符串才结束;返回位置包含接受字符串长度;
func zuntil(src []CodeChar, p int, et string) (np int, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !(et == "\"") {
				np, err = zuntil(src, np, ")")
			}
		case '[':
			np += 1
			if !(et == "\"") {
				np, err = zuntil(src, np, "]")
			}
		case '{':
			np += 1
			if !(et == "\"") {
				np, err = zuntil(src, np, "}")
			}
		case ')':
			if et == ")" {
				return np + 1, nil
			} else {
				np += 1
			}
		case ']':
			if et == "]" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '}':
			if et == "}" {
				return np + 1, nil
			} else {
				np += 1
			}
		case '\'':
			np += 1
			if !(et == "\"") {
				np, err = zuntil(src, np, "'")
			}
		case '"':
			if et == "\"" {
				return np + 1, nil
			}
			np += 1
			np, err = zuntil(src, np, "\"")
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if et == "\"" {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, err
		}
		if bytes.HasPrefix(src[np:], U1(et)) {
			return np + len(et), nil
		}
	}
	return np, err
}

// 直到找到多个字符串中的一个才结束;返回位置不包含结束字符串长度;
// 直到找到多个字符串中的一个才结束;返回位置不包含结束字符串长度;
func zuntils(src []CodeChar, p int, et []string) (np int, etma string, err error) {
	np = p
	for np < len(src) {
		switch src[np] {
		case '(':
			np += 1
			if !ins("\"", et...) {
				np, err = zuntil(src, np, ")")
			}
		case '[':
			np += 1
			if !ins("\"", et...) {
				np, err = zuntil(src, np, "]")
			}
		case '{':
			np += 1
			if !ins("\"", et...) {
				np, err = zuntil(src, np, "}")
			}
		case ')':
			if ins(")", et...) {
				return np, ")", nil
			} else {
				np += 1
			}
		case ']':
			if ins("]", et...) {
				return np, "]", nil
			} else {
				np += 1
			}
		case '}':
			if ins("}", et...) {
				return np, "}", nil
			} else {
				np += 1
			}
		case '\'':
			np += 1
			if !ins("\"", et...) {
				np, err = zuntil(src, np, "'")
			}
		case '"':
			if ins("\"", et...) {
				return np, "\"", nil
			}
			np += 1
			np, err = zuntil(src, np, "\"")
		case '\\': //后面可以有, unicode"\u3666",hex"\hfe","\t","\r","\n","\"","\\"
			np += 1
			if ins("\"", et...) {
				switch src[np] {
				case 'x':
					np += 3
				case 'u':
					np += 9
				case 'h':
					np += 3
				case 't':
					np += 1
				case 'r':
					np += 1
				case 'n':
					np += 1
				case '\'':
					np += 1
				case '"':
					np += 1
				case '\\':
					np += 1
				case 'd': //regex \d
					np += 1
				case 's': //regex \s
					np += 1
				case 'p': //regex \p{HAN} \p{PUNCT}
					np += 1
				default:
					return np, etma, errors.New("error at:" + Is(np) + " unknow to escape char:" + s([]byte{src[np]}))
				}
			}
		default:
			np += 1
		}
		if err != nil {
			return np, etma, err
		}
		for _, etv := range et {
			if bytes.HasPrefix(src[np:], U1(etv)) {
				return np, etma, nil
			}
		}
	}
	return np, etma, err
}

func psz2(a []U1) {
	for _, v := range a {
		dpr(s(v))
	}
}

func codeFirstWord(src []CodeChar, p int) string {
	i := bytes.IndexAny(src[p:], " \t\r\n+-*/({[!@#$%^&*<>,./?:;'\"|\\`~")
	if i != -1 {
		return s(src[p : p+i])
	}
	return ""
}

func codeLineSplit(li []CodeChar) (phs [][]CodeChar) {
	re := regexp.MustCompile("([ \t]+|[a-z" + cnc + "_][a-z0-9" + cnc + "_]+|[\r\n]+|[0-9]+([.][0-9]+)?([e][0-9]+)?|[`][^`]*[`]|{|}|[\\[]|[\\]]|[(]|[)]|[\\+]|[-]|[*]|[/]|[%]|&|[|]|~|^|<<|>>|&~|[+]=|-=||[*]=|/=|%=|&=|[|]=|~=|<<=|>>=|&~=|&&|[|][|]|[+][+]|[-][-]|==|<|>|=|!||!=|<=|>=|:=|...|,|.|;|:|[?]|#)")
	ms := re.FindAllSubmatchIndex(li, -1)
	pr := 0
	for i := 0; i < len(ms); i += 1 {
		if pr != ms[i][0] {
			phs = append(phs, li[pr:ms[i][0]])
		}
		phs = append(phs, li[ms[i][0]:ms[i][1]])
		pr = ms[i][1]
	}
	if pr != len(li) {
		phs = append(phs, li[pr:])
	}
	return phs
}

func ruenq(v rune) string {
	return quoteChar(v)
}

func rudeq(v string) rune {
	return unquoteChar(v)
}

func quoteChar(v rune) string {
	if cncm[v] {
		return "'" + string([]rune{v}) + "'"
	} else {
		switch v {
		case 0:
			return "'\\x00'"
		case '\\':
			return "'\\\\'"
		case '\r':
			return "'\\r'"
		case '\n':
			return "'\\n'"
		case '\t':
			return "'\\t'"
		case '\'':
			return "'\\''"
		default:
			if v < 32 {
				return "'\\" + fmt.Sprintf("%02x", v) + "'"
			} else if v == 127 {
				return "'\\" + fmt.Sprintf("%02x", 127) + "'"
			} else {
				return "'" + string([]rune{v}) + "'"
			}
		}
	}
}

func unquoteChar(v string) (r rune) {
	if len(v) > 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		v0 := v[1 : len(v)-1]
		if v0[0] == '\\' {
			switch v0[1:] {
			case "\\":
				return '\\'
			case "r":
				return '\r'
			case "n":
				return '\n'
			case "t":
				return '\t'
			case "'":
				return '\''
			default:
				if v0[1] == 'x' {
					return rune(hI(v0[1:]))
				} else if v0[1] == 'u' {
					return rune(hI(v0[1:]))
				}
				E("unknow enescape sequence", v)
			}
		} else {
			return []rune(v0)[0]
		}
	}
	return 0
}

// bool return string;
func Brs(b bool, v string) string {
	if b {
		return v
	}
	return ""
}

func BufWriteln(bf *bytes.Buffer, bs U1) (wn int, er error) {
	n, _ := bf.Write(bs)
	n1, er1 := bf.Write(U1{'\n'})
	return n + n1, er1
}

// convert string to regex string;
func srs(a string) (o string) {
	obs := U1{}
	for _, b := range U1(a) {
		switch b {
		case '*':
			obs = append(obs, U1("\\*")...)
		case '?':
			obs = append(obs, U1("\\?")...)
		case '.':
			obs = append(obs, U1("\\.")...)
		case '+':
			obs = append(obs, U1("\\+")...)
		case '(':
			obs = append(obs, U1("\\(")...)
		case ')':
			obs = append(obs, U1("\\)")...)
		case '[':
			obs = append(obs, U1("\\[")...)
		case ']':
			obs = append(obs, U1("\\]")...)
		case '{':
			obs = append(obs, U1("\\{")...)
		case '}':
			obs = append(obs, U1("\\}")...)
		case '\\':
			obs = append(obs, U1("\\\\")...)
		case '-':
			obs = append(obs, U1("\\-")...)
		default:
			obs = append(obs, b)
		}
	}
	return string(obs)
}

func WordChainQuestionMatch(wc, queswc []string) bool {
	wcs := ""
	for i := 0; i < len(wc); i += 1 {
		if i == 0 {
			wcs += wc[i]
		} else {
			wcs += " " + wc[i]
		}
	}
	queswcres := ""
	for i := 0; i < len(queswc); i += 1 {
		if queswc[i] == "?" {
			queswcres += ".*?"
		} else {
			if i == 0 {
				queswcres += srs(queswc[i])
			} else {
				queswcres += " " + srs(queswc[i])
			}
		}
	}
	re, bre := regexp.Compile(queswcres)
	if bre == nil {
		return re.MatchString(wcs)
	}
	return false
}

func Imod(v1, v2 I) I {
	return v1 % v2
}

func Umod(v1, v2 U) U {
	return v1 % v2
}

func dmod(v1, v2 i8) i8 {
	return v1 % v2
}

func umod(v1, v2 u8) u8 {
	return v1 % v2
}

func fmod(v1, v2 f8) f8 {
	return (f8(v1/v2) - f8(i8(v1/v2))) * v2
}

func f4mod(v1, v2 f4) f4 {
	return (f4(v1/v2) - f4(i8(v1/v2))) * v2
}

func date2days(year, mon, day i8) i8 {
	monday := i8(0)
	for moni := i8(1); moni <= mon; moni += 1 {
		switch moni {
		case 1, 3, 5, 7, 8, 10, 12:
			monday += 31
			if moni == mon && !(day >= 1 && day <= 31) {
				ppr("月份日期错误")
			}
		case 2:
			if year%4 == 0 && year%100 != 0 || year%400 == 0 {
				monday += 29
				if moni == mon && !(day >= 1 && day <= 29) {
					ppr("月份日期错误")
				}
			} else {
				monday += 28
				if moni == mon && !(day >= 1 && day <= 28) {
					ppr("月份日期错误")
				}
			}
		case 4, 6, 9, 11:
			monday += 30
			if moni == mon && !(day >= 1 && day <= 30) {
				ppr("月份日期错误")
			}
		default:
			ppr("月份值错误")
		}
	}
	return 365*year + (year/4 - (year / 100) + (year / 400)) + monday + day
}

func fm(fs s, v any) string {
	return fmt.Sprintf(fs, v)
}

func nt2wtz(na i8) U1 {
	return U1(nt2wt(na))
}

// nano time to wlbai time format:D20251104T160418.193878024
func nt2wt(na i8) string {
	na = dabs(na)
	t1 := time.Unix(na/1000000000, na%1000000000) //会自动本地时区
	formatstr := t1.Format("D20060102T150405.999999999")
	return formatstr
	nasec := na % 1000000000
	na /= 1000000000
	sec := na % 60
	na -= sec
	min := (na % 3600) / 60
	na -= min * 60
	hour := (na % (24 * 3600)) / 3600
	na -= hour * 3600
	if na == 0 {
		if nasec > 0 {
			return "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec) + "." + fm("%09d", nasec)
		} else {
			return "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec)
		}
	} else {
		days := na / (24 * 3600)
		year, mon, day := days2date(days)
		if nasec > 0 {
			return "D" + fm("%04d", year) + fm("%02d", mon) + fm("%02d", day) + "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec) + "." + fm("%09d", nasec)
		} else {
			return "D" + fm("%04d", year) + fm("%02d", mon) + fm("%02d", day) + "T" + fm("%02d", hour) + fm("%02d", min) + fm("%02d", sec)
		}
	}
}

// time.Time to wlbai time format;
func tmwt(t time.Time) string {
	return t.Format("D20060102T150405.999999999")
}

// wlbai time format to time.Time
func wttm(wt string) (t time.Time, er error) {
	var tie error
	switch len(wt) {
	case 31:
		t, tie = time.Parse("D20060102T150405.999999999Z0700", s(wt))
	case 28:
		t, tie = time.Parse("D20060102T150405.999999Z0700", s(wt))
	case 25:
		t, tie = time.Parse("D20060102T150405.999Z0700", s(wt))
	case 21:
		t, tie = time.Parse("D20060102T150405Z0700", s(wt))
	case 19:
		t, tie = time.Parse("D20060102T1504Z0700", s(wt))
	case 14:
		if wt[9] == 'Z' {
			t, tie = time.Parse("D20060102Z0700", s(wt))
		} else {
			t, tie = time.ParseInLocation("D20060102T1504", s(wt), time.Local)
		}
	case 26:
		t, tie = time.ParseInLocation("D20060102T150405.999999999", s(wt), time.Local)
	case 23:
		t, tie = time.ParseInLocation("D20060102T150405.999999", s(wt), time.Local)
	case 20:
		t, tie = time.ParseInLocation("D20060102T150405.999", s(wt), time.Local)
	case 16:
		t, tie = time.ParseInLocation("D20060102T150405", s(wt), time.Local)
	case 9:
		t, tie = time.ParseInLocation("D20060102", s(wt), time.Local)
	default:
		tie = errors.New("未知字符串时间表达式:" + wt)
	}
	return t, tie
}

func days2date(days i8) (year, mon, day i8) {
	basetime := time.Date(0, 0, 0, 0, 0, 0, 0, time.UTC)
	targettime := basetime.Add(time.Duration(days) * 24 * time.Hour)
	return i8(targettime.Year()), i8(targettime.Month()), i8(targettime.Day())
}

// 获取年对应月的天数;
func YearMonthDay(year, month int) int {
	monthdaymax := 31
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		monthdaymax = 31
	case 4, 6, 9, 11:
		monthdaymax = 30
	case 2:
		if year > 0 {
			if year%4 == 0 && year%100 != 0 {
				monthdaymax = 29
			} else if year%400 == 0 {
				monthdaymax = 29
			} else {
				monthdaymax = 28
			}
		}
	}
	return monthdaymax
}

func z16(v U1) U1 {
	if len(v) > 16 {
		return v[:16]
	}
	return v
}

func z32(v U1) U1 {
	if len(v) > 32 {
		return v[:32]
	}
	return v
}

func z64(v U1) U1 {
	if len(v) > 64 {
		return v[:64]
	}
	return v
}

func z128(v U1) U1 {
	if len(v) > 128 {
		return v[:128]
	}
	return v
}

func z256(v U1) U1 {
	if len(v) > 256 {
		return v[:256]
	}
	return v
}

func z512(v U1) U1 {
	if len(v) > 512 {
		return v[:512]
	}
	return v
}

func s16(v s) s {
	if len(v) > 16 {
		return v[:16]
	}
	return v
}

func s32(v s) s {
	if len(v) > 32 {
		return v[:32]
	}
	return v
}

func s64(v s) s {
	if len(v) > 64 {
		return v[:64]
	}
	return v
}

func s128(v s) s {
	if len(v) > 128 {
		return v[:128]
	}
	return v
}

func s256(v s) s {
	if len(v) > 256 {
		return v[:256]
	}
	return v
}

func s512(v s) s {
	if len(v) > 512 {
		return v[:512]
	}
	return v
}

func zs16(v any) s {
	switch n := v.(type) {
	case U1:
		return s(z16(n))
	case s:
		return s16(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs32(v any) s {
	switch n := v.(type) {
	case U1:
		return s(z32(n))
	case s:
		return s32(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs64(v any) s {
	switch n := v.(type) {
	case U1:
		return s(z64(n))
	case s:
		return s64(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs128(v any) s {
	switch n := v.(type) {
	case U1:
		return s(z128(n))
	case s:
		return s128(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs256(v any) s {
	switch n := v.(type) {
	case U1:
		return s(z256(n))
	case s:
		return s256(n)
	default:
		return fm("%v", v)
	}
	return ""
}

func zs512(v any) s {
	switch n := v.(type) {
	case U1:
		return s(z512(n))
	case s:
		return s512(n)
	default:
		return fm("%v", v)
	}
	return ""
}

// string cn char width length;
func scl(v s) int {
	vu := []rune(v)
	var encnt, cncnt int
	for _, c := range vu {
		if c >= 1 && c < 128 {
			encnt += 1
		} else {
			cncnt += 1
		}
	}
	return cncnt + encnt/2
}

func parseNum(li U1, p int) (num float64, pn int, b bool) {
	//解析og2数值;
	if len(li) == 0 {
		return 0, 0, false
	}
	np := p
	if li[np] == '-' && isd(li[np+1]) {
		np += 1
	}
	var n1e, n2b, n2e, n3b int
	if isd(li[np+1]) {
		np += 1
		for ; np < len(li); np += 1 {
			if isd(li[np]) {
				continue
			} else if li[np] == '.' && isd(li[np+1]) {
				np += 2
				for ; np < len(li); np += 1 {
					if isd(li[np]) {
						continue
					} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
						n1e = np
						n3b = np + 2
						np += 3
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '.' && isd(li[np+1]) {
								np += 2
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									}
								}
								return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
							}
						}
						return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
					} else if li[np] == '*' && isd(li[np+1]) {
						n1e = np
						n2b = np + 1
						np += 2
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '.' && isd(li[np+1]) {
								np += 2
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
										n2e = np
										n3b = np + 2
										np += 3
										for ; np < len(li); np += 1 {
											if isd(li[np]) {
												continue
											} else if li[np] == '.' && isd(li[np+1]) {
												np += 2
												for ; np < len(li); np += 1 {
													if isd(li[np]) {
														continue
													}
												}
												return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
											} else {
												break
											}
										}
										return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
									} else {
										break
									}
								}
								return math.Pow(szf(li[p:n1e]), szf(li[n2b:np])), np, true
							} else {
								break
							}
						}
						return szf(li[p:n1e]) * szf(li[n2b:np]), np, true
					} else {
						break
					}
				}
				return szf(li[p:np]), np, true
			} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
				n1e = np
				n3b = np + 2
				np += 3
				for ; np < len(li); np += 1 {
					if isd(li[np]) {
						continue
					} else if li[np] == '.' && isd(li[np+1]) {
						np += 2
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							}
						}
						return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
					} else {
						break
					}
				}
				return math.Pow(szf(li[p:n1e]), szf(li[n3b:np])), np, true
			} else if li[np] == '*' && isd(li[np+1]) {
				n1e = np
				n2b = np + 1
				np += 2
				for ; np < len(li); np += 1 {
					if isd(li[np]) {
						continue
					} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
						n2e = np
						n3b = np + 2
						np += 3
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '.' && isd(li[np+1]) {
								np += 2
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									}
								}
								return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
							} else {
								break
							}
						}
						return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
					} else if li[np] == '.' && isd(li[np+1]) {
						np += 2
						for ; np < len(li); np += 1 {
							if isd(li[np]) {
								continue
							} else if li[np] == '*' && li[np+1] == '*' && isd(li[np+2]) {
								n2e = np
								n3b = np + 2
								np += 3
								for ; np < len(li); np += 1 {
									if isd(li[np]) {
										continue
									} else if li[np] == '.' && isd(li[np+1]) {
										np += 2
										for ; np < len(li); np += 1 {
											if isd(li[np]) {
												continue
											}
										}
										return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
									} else {
										break
									}
								}
								return szf(li[p:n1e]) * math.Pow(szf(li[n2b:n2e]), szf(li[n3b:np])), np, true
							} else {
								break
							}
						}
						return szf(li[p:n1e]) * szf(li[n2b:np]), np, true
					} else {
						break
					}
				}
				return szf(li[p:n1e]) * szf(li[n2b:np]), np, true
			} else {
				break
			}
		}
		return szf(li[p:np]), np, true
	}
	return 0, 0, false
}

// dir compare with file size and time;
func dicmp(dir1, dir2 s) (di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq []string) {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	dicmpi(dir1, dir2, dir1, true, 0, &di1dinotin2, &di1finotin2, &sizemodnoteq, &hashnoteq)
	dicmpi(dir2, dir1, dir2, false, 0, &di2dinotin1, &di2finotin1, nil, nil)
	return di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq
}

// dir compare inner;hashcomparetype 0 no hash compare, 1 after size and time compare, 2 always compare with hash first;
func dicmpi(dir1rt, dir2rt, dir1 s, bchecksizemodtime bool, hashcomparetype int, di1dinotin2, di1finotin2, sizemodnoteq, hashnoteq *[]string) {
	dies, _ := os.ReadDir(dir1)
	if len(dies) > 0 {
		for _, di := range dies {
			dif, dife := di.Info()
			if dife != nil {
				dpr(dife)
				continue
			}
			if di.IsDir() {
				dipa := distd(dir1 + "/" + di.Name())
				if !die(dir2rt + "/" + dipa[len(dir1rt):]) {
					*di1dinotin2 = append(*di1dinotin2, dipa+"\t"+ds(dif.Size())+"\t"+tfntsec(dif.ModTime()))
				}
				dicmpi(dir1rt, dir2rt, dir1+"/"+di.Name(), bchecksizemodtime, hashcomparetype, di1dinotin2, di1finotin2, sizemodnoteq, hashnoteq)
			} else {
				fipa := fistd(dir1 + "/" + di.Name())
				if !fie(dir2rt + "/" + fipa[len(dir1rt):]) {
					*di1finotin2 = append(*di1finotin2, fipa+"\t"+ds(dif.Size())+"\t"+tfntsec(dif.ModTime()))
				} else if bchecksizemodtime {
					st1, _ := os.Stat(fipa)
					st2, _ := os.Stat(dir2rt + "/" + fipa[len(dir1rt):])
					if hashcomparetype == 2 {
						f1sha256 := fisha1(fipa)
						f2sha256 := fisha1(dir2rt + "/" + fipa[len(dir1rt):])
						if f1sha256 != f2sha256 {
							*hashnoteq = append(*hashnoteq, fipa+"\t"+ds(st1.Size())+"\t"+tfntsec(st1.ModTime())+"\t"+f1sha256+"\t"+fistd(dir2rt+"/"+fipa[len(dir1rt):])+"\t"+ds(st2.Size())+"\t"+tfntsec(st2.ModTime())+"\t"+f2sha256)
						}
					} else {
						if st1.Size() != st2.Size() || st1.ModTime() != st2.ModTime() {
							*sizemodnoteq = append(*sizemodnoteq, fipa+"\t"+ds(st1.Size())+"\t"+tfntsec(st1.ModTime())+"\t"+fistd(dir2rt+"/"+fipa[len(dir1rt):])+"\t"+ds(st2.Size())+"\t"+tfntsec(st2.ModTime()))
						} else if hashcomparetype == 1 {
							f1sha256 := fisha1(fipa)
							f2sha256 := fisha1(dir2rt + "/" + fipa[len(dir1rt):])
							if f1sha256 != f2sha256 {
								*hashnoteq = append(*hashnoteq, fipa+"\t"+ds(st1.Size())+"\t"+tfntsec(st1.ModTime())+"\t"+f1sha256+"\t"+fistd(dir2rt+"/"+fipa[len(dir1rt):])+"\t"+ds(st2.Size())+"\t"+tfntsec(st2.ModTime())+"\t"+f2sha256)
							}
						}
					}
				}
			}
		}
	}
}

// dir compare report;
func dicmpr(dir1, dir2 s) (report []byte) {
	return dicmphar(dir1, dir2, 0)
}

// dir compare report;
func dicmphaonlyr(dir1, dir2 s) (report []byte) {
	return dicmphar(dir1, dir2, 2)
}

func maxd(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func mind(a, b int64) int64 {
	if a > b {
		return b
	}
	return a
}

// dir compare report with hash compare;hashcomparetype 0 no hash compare, 1 after size and time compare, 2 always compare with hash first;
func dicmphar(dir1, dir2 s, hashcomparetype int) (report []byte) {
	di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq := dicmha(dir1, dir2, hashcomparetype)
	if len(sizemodnoteq) > 0 {
		report = append(report, U1("dircmp 文件大小修改时间不同:\n")...)
		fiinds := []int{}
		modtims := []int64{}
		for i, fi := range sizemodnoteq {
			st, ste := os.Stat(stf(fi, "\t"))
			if ste == nil {
				fiinds = append(fiinds, i)
				modtims = append(modtims, maxd(st.ModTime().UnixMilli(), fntsec(stb(fi, "\t")).UnixMilli()))
			}
		}
		var itmp int
		var mtmp int64
		qsn[int64](
			dcmp,
			func(i int) {
				itmp = fiinds[i]
				mtmp = modtims[i]
			},
			func(i, j int) {
				fiinds[j], fiinds[i] = fiinds[i], fiinds[j]
				modtims[j], modtims[i] = modtims[i], modtims[j]
			},
			func(i int) {
				fiinds[i] = itmp
				modtims[i] = mtmp
			}, modtims, 0, len(modtims)-1)
		for in := len(fiinds) - 1; in >= 0; in -= 1 {
			ind := fiinds[in]
			fi := sizemodnoteq[ind]
			report = append(report, U1(fi)...)
			report = append(report, '\n')
		}
	}
	if len(hashnoteq) > 0 {
		report = append(report, U1("dircmp 哈希值不同:\n")...)
		for _, fi := range hashnoteq {
			report = append(report, U1(fi)...)
			report = append(report, '\n')
		}
	}
	if len(di1dinotin2) > 0 {
		report = append(report, U1("dircmp 目录 "+dir1+" 有 "+dir2+" 没:\n")...)
		for _, di := range di1dinotin2 {
			report = append(report, U1(di)...)
			report = append(report, '\n')
		}
	}
	if len(di1finotin2) > 0 {
		report = append(report, U1("dircmp 文件 "+dir1+" 有 "+dir2+" 没:\n")...)
		for _, fi := range di1finotin2 {
			report = append(report, U1(fi)...)
			report = append(report, '\n')
		}
	}
	if len(di2dinotin1) > 0 {
		report = append(report, U1("dircmp 目录"+dir1+" 没 "+dir2+" 有:\n")...)
		for _, di := range di2dinotin1 {
			report = append(report, U1(di)...)
			report = append(report, '\n')
		}
	}
	if len(di2finotin1) > 0 {
		report = append(report, U1("dircmp 文件"+dir1+" 没 "+dir2+" 有:\n")...)
		for _, fi := range di2finotin1 {
			report = append(report, U1(fi)...)
			report = append(report, '\n')
		}
	}
	if len(report) == 0 {
		report = append(report, U1("相同")...)
	}
	return report
}

// dir compare with hash compare;
func dicmha(dir1, dir2 s, hashcomparetype int) (di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq []string) {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	dicmpi(dir1, dir2, dir1, true, hashcomparetype, &di1dinotin2, &di1finotin2, &sizemodnoteq, &hashnoteq)
	dicmpi(dir2, dir1, dir2, false, hashcomparetype, &di2dinotin1, &di2finotin1, nil, nil)
	return di1dinotin2, di1finotin2, di2dinotin1, di2finotin1, sizemodnoteq, hashnoteq
}

// map[string]bool join keys
func msbjk(m map[s]bool) string {
	bs := U1{}
	for k, _ := range m {
		if len(bs) > 0 {
			bs = append(bs, ',')
		}
		bs = append(bs, U1(k)...)
	}
	return s(bs)
}

// map[string]bool join sort keys
func msbjsk(m map[s]bool) string {
	bs := U1{}
	keys := []s{}
	for k, _ := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if len(bs) > 0 {
			bs = append(bs, ',')
		}
		bs = append(bs, U1(k)...)
	}
	return s(bs)
}

func in(a any, aa ...any) bool {
	for _, v := range aa {
		if as(a) == as(v) {
			return true
		}
	}
	return false
}

func ins(a any, aa ...string) bool {
	for _, v := range aa {
		if as(a) == as(v) {
			return true
		}
	}
	return false
}

func notin(a any, aa ...any) bool {
	for _, v := range aa {
		if as(a) == as(v) {
			return false
		}
	}
	return true
}

// mod 差多少
func modmiss[T Integer](size, blocksize T) T {
	if size%blocksize == 0 {
		return 0
	} else {
		return blocksize - size%blocksize
	}
}

func workdir() string {
	wordir, _ := os.Getwd()
	return wordir
}

// find sub path
func fdsubpa(subpath string) string {
	if fie(subpath) {
		return subpath
	}
	apdi := appdir()
	if fie(apdi + subpath) {
		return apdi + subpath
	}
	wdir := workdir()
	if fie(wdir + "/" + subpath) {
		return wdir + "/" + subpath
	}
	seinds := psr.FindAllStringSubmatchIndex(apdi, -1)
	for _, ind := range seinds {
		if fie(apdi[:ind[1]] + subpath) {
			return apdi[:ind[1]] + subpath
		}
	}
	rightfilepath := ""
	dialldi(apdi, func(path string, islink bool, de fs.DirEntry) error {
		if fie(path + subpath) {
			rightfilepath = path + subpath
			return e("found")
		}
		return nil
	})
	dialldi(wdir, func(path string, islink bool, de fs.DirEntry) error {
		if fie(path + subpath) {
			rightfilepath = path + subpath
			return e("found")
		}
		return nil
	})
	if len(rightfilepath) > 0 {
		return rightfilepath
	}
	path := os.Getenv("Path")
	var pathls []string
	if runtime.GOOS == "Windows" {
		pathls = strings.Split(path, ";")
	} else {
		pathls = strings.Split(path, ":")
	}
	for _, pa := range pathls {
		if fie(strs(pa) + "/" + subpath) {
			return strs(pa) + "/" + subpath
		}
	}
	wpr("not exist:", subpath)
	return subpath
}

// Point 定义二维坐标点
type Point struct {
	X, Y float64
}

// **degree（阶数）**：推荐使用 **3阶**（三次B样条），曲线光滑度最佳；2阶为二次B样条，光滑度稍弱但计算更快。
// **num（生成点数量）**：数值越大，曲线越细腻，一般取 50~200 即可满足可视化需求。
// - 原始点集数量需 **≥ 阶数 + 1**（如3阶B样条至少需要4个原始点）。
// BSplineFit 生成B样条曲线
// points: 输入的原始坐标点
// degree: 样条曲线阶数（2阶-二次，3阶-三次，推荐3阶更光滑）
// num: 生成的光滑曲线上的点数量
func BSplineFitP(points []Point, degree, num int) ([]Point, error) {
	n := len(points)
	if n < degree+1 {
		return nil, fmt.Errorf("控制点数量需≥阶数+1, 当前n=%d, degree=%d", n, degree)
	}
	if num < 2 {
		return nil, fmt.Errorf("生成点数量需≥2")
	}

	// 1. 构造节点向量（均匀B样条）
	m := n + degree + 1
	knots := make([]float64, m)
	for i := 0; i < m; i++ {
		if i <= degree {
			knots[i] = 0
		} else if i > degree && i < n {
			knots[i] = float64(i-degree) / float64(n-degree)
		} else {
			knots[i] = 1
		}
	}

	// 2. 计算基函数值（德布尔-考克斯算法）
	var basis func(i, k int, t float64) float64
	basis = func(i, k int, t float64) float64 {
		if k == 0 {
			if knots[i] <= t && t < knots[i+1] {
				return 1.0
			}
			return 0.0
		}
		den1 := knots[i+k] - knots[i]
		term1 := 0.0
		if den1 != 0 {
			term1 = (t - knots[i]) / den1 * basis(i, k-1, t)
		}

		den2 := knots[i+k+1] - knots[i+1]
		term2 := 0.0
		if den2 != 0 {
			term2 = (knots[i+k+1] - t) / den2 * basis(i+1, k-1, t)
		}
		return term1 + term2
	}

	// 3. 生成光滑曲线上的点
	result := make([]Point, num)
	for idx := 0; idx < num; idx++ {
		t := float64(idx) / float64(num-1) // t ∈ [0,1]
		var x, y float64
		for i := 0; i < n; i++ {
			b := basis(i, degree, t)
			x += points[i].X * b
			y += points[i].Y * b
		}
		result[idx] = Point{X: x, Y: y}
	}
	return result, nil
}
func BSplineFit(x, y []float64, degree, num int) (outx, outy []float64, er error) {
	n := len(x)
	if n < degree+1 {
		return nil, nil, fmt.Errorf("控制点数量需≥阶数+1, 当前n=%d, degree=%d", n, degree)
	}
	if num < 2 {
		return nil, nil, fmt.Errorf("生成点数量需≥2")
	}
	// 1. 构造节点向量（均匀B样条）
	m := n + degree + 1
	knots := make([]float64, m)
	for i := 0; i < m; i++ {
		if i <= degree {
			knots[i] = 0
		} else if i > degree && i < n {
			knots[i] = float64(i-degree) / float64(n-degree)
		} else {
			knots[i] = 1
		}
	}

	// 2. 计算基函数值（德布尔-考克斯算法）
	var basis func(i, k int, t float64) float64
	basis = func(i, k int, t float64) float64 {
		if k == 0 {
			if knots[i] <= t && t < knots[i+1] {
				return 1.0
			}
			return 0.0
		}
		den1 := knots[i+k] - knots[i]
		term1 := 0.0
		if den1 != 0 {
			term1 = (t - knots[i]) / den1 * basis(i, k-1, t)
		}

		den2 := knots[i+k+1] - knots[i+1]
		term2 := 0.0
		if den2 != 0 {
			term2 = (knots[i+k+1] - t) / den2 * basis(i+1, k-1, t)
		}
		return term1 + term2
	}

	// 3. 生成光滑曲线上的点
	outx = make([]float64, num)
	outy = make([]float64, num)
	for idx := 0; idx < num; idx++ {
		t := float64(idx) / float64(num-1) // t ∈ [0,1]
		var x1, y1 float64
		for i := 0; i < n; i++ {
			b := basis(i, degree, t)
			x1 += x[i] * b
			y1 += y[i] * b
		}
		outx[idx] = x1
		outy[idx] = y1
	}
	return outx, outy, nil
}

// 2D坐标结构体
type Point2D struct {
	X, Y float64
}

// 3D坐标结构体
type Point3D struct {
	X, Y, Z float64
}

// 2D路径放样：输入原始点集+放样间隔，返回放样点集
func LoftPoints2D(original []Point2D, interval float64) []Point2D {
	if len(original) < 2 || interval <= 0 {
		return original // 点太少或间隔非法，返回原数据
	}

	var loft []Point2D
	totalLen := 0.0                                // 路径总长度
	segLens := make([]float64, 0, len(original)-1) // 每段长度

	// 1. 计算每段长度和总长度
	for i := 0; i < len(original)-1; i++ {
		dx := original[i+1].X - original[i].X
		dy := original[i+1].Y - original[i].Y
		segLen := math.Hypot(dx, dy)
		segLens = append(segLens, segLen)
		totalLen += segLen
	}

	// 2. 生成放样点（从起点开始，按间隔步进）
	currentPos := 0.0
	loft = append(loft, original[0]) // 加入起点

	for currentPos < totalLen-interval/10 { // 避免浮点误差漏终点
		currentPos += interval
		// 找到当前位置所在的线段
		segIdx := 0
		remain := currentPos
		for segIdx < len(segLens) && remain > segLens[segIdx] {
			remain -= segLens[segIdx]
			segIdx++
		}
		// 线段首尾点
		p1 := original[segIdx]
		p2 := original[segIdx+1]
		// 插值比例
		ratio := remain / segLens[segIdx]
		// 生成放样点
		loftPt := Point2D{
			X: p1.X + (p2.X-p1.X)*ratio,
			Y: p1.Y + (p2.Y-p1.Y)*ratio,
		}
		loft = append(loft, loftPt)
	}

	// 3. 加入终点（确保必含）
	loft = append(loft, original[len(original)-1])
	return loft
}

// 3D路径放样：逻辑同2D，多Z轴
func LoftPoints3D(original []Point3D, interval float64) []Point3D {
	if len(original) < 2 || interval <= 0 {
		return original
	}

	var loft []Point3D
	totalLen := 0.0
	segLens := make([]float64, 0, len(original)-1)

	// 计算每段长度
	for i := 0; i < len(original)-1; i++ {
		dx := original[i+1].X - original[i].X
		dy := original[i+1].Y - original[i].Y
		dz := original[i+1].Z - original[i].Z
		segLen := math.Sqrt(dx*dx + dy*dy + dz*dz)
		segLens = append(segLens, segLen)
		totalLen += segLen
	}

	// 生成放样点
	currentPos := 0.0
	loft = append(loft, original[0])
	for currentPos < totalLen-interval/10 {
		currentPos += interval
		segIdx, remain := 0, currentPos
		for segIdx < len(segLens) && remain > segLens[segIdx] {
			remain -= segLens[segIdx]
			segIdx++
		}
		p1, p2 := original[segIdx], original[segIdx+1]
		ratio := remain / segLens[segIdx]
		loftPt := Point3D{
			X: p1.X + (p2.X-p1.X)*ratio,
			Y: p1.Y + (p2.Y-p1.Y)*ratio,
			Z: p1.Z + (p2.Z-p1.Z)*ratio,
		}
		loft = append(loft, loftPt)
	}
	loft = append(loft, original[len(original)-1])
	return loft
}

// 计算总体方差
func PupulationVariance[T Float](items []T, out_pv, out_num, out_sqare_sum, out_sum_result *T) {
	n := len(items)
	if out_num != nil {
		n += int(*out_num)
	}
	for _, it := range items {
		*out_sqare_sum += it * it
		*out_sum_result += it
		*out_num += 1
	}
	*out_pv = ((*out_num)*(*out_sqare_sum) - (*out_sum_result)*(*out_sum_result)) / ((*out_num) * (*out_num))
}

// 计算样本方差
func SampleVariance[T Float](items []T, out_pv, out_num, out_sqare_sum, out_sum_result *T) {
	n := len(items)
	if out_num != nil {
		n += int(*out_num)
	}
	for _, it := range items {
		*out_sqare_sum += it * it
		*out_sum_result += it
		*out_num += 1
	}
	*out_pv = ((*out_num)*(*out_sqare_sum) - (*out_sum_result)*(*out_sum_result)) / ((*out_num) * ((*out_num) - 1))
}

func f4sSumLastN(sl []float32, n int) (rl float32) {
	for i := len(sl) - n; i < len(sl); i += 1 {
		rl += sl[i]
	}
	return rl
}

func fsSumLastN(sl []float64, n int) (rl float64) {
	for i := len(sl) - n; i < len(sl); i += 1 {
		rl += sl[i]
	}
	return rl
}

func PcmAmps(pcmvals []int16, insamplerate, outsamplerate int) (amp []float32) {
	//最好保存中间一段特征, 连发音识别更好;
	type WavPoint struct {
		Val  int16
		Side int8
		Pts  []*WavPoint
	}
	var curside *WavPoint
	var sides []*WavPoint
	for i := 0; i < len(pcmvals); i += 1 {
		va := pcmvals[i]
		vp := &WavPoint{Val: va}
		//dpr("vai", vai, "sidepoint", va)
		if curside == nil {
			vp.Side = 0
			curside = vp
		} else if curside.Side == 0 {
			if vp.Val > curside.Val {
				curside.Side = 1
			} else {
				curside.Side = 2
			}
			curside.Pts = append(curside.Pts, vp)
		} else {
			switch curside.Side {
			case 2:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val <= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 1
					//dpr("vai", i, "curside", curside)
				}
			case 1:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val >= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 2
					//dpr("vai", i, "new curside", curside)
				}
			default:
				ppr("不可能没有边类型:", curside.Side)
			}
		}
		if i == len(pcmvals)-1 {
			sides = append(sides, curside)
		}
	}
	pts := []Point{}
	sampn := 0
	for _, si := range sides {
		switch si.Side {
		case 1:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		case 2:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		default:
			ppr("error")
		}
	}
	num := int(f8(outsamplerate) * (f8(len(pcmvals)) * f8(1) / f8(insamplerate)))
	amppts, _ := BSplineFitP(pts, 3, num)
	for _, am := range amppts {
		amp = append(amp, float32(am.Y)/32767)
	}
	return amp
}

func PcmAmpsUp(pcmvals []int16, insamplerate, outsamplerate int) (amp []float32) {
	//最好保存中间一段特征, 连发音识别更好;
	type WavPoint struct {
		Val  int16
		Side int8
		Pts  []*WavPoint
	}
	var curside *WavPoint
	var sides []*WavPoint
	for i := 0; i < len(pcmvals); i += 1 {
		va := pcmvals[i]
		vp := &WavPoint{Val: va}
		//dpr("vai", vai, "sidepoint", va)
		if curside == nil {
			vp.Side = 0
			curside = vp
		} else if curside.Side == 0 {
			if vp.Val > curside.Val {
				curside.Side = 1
			} else {
				curside.Side = 2
			}
			curside.Pts = append(curside.Pts, vp)
		} else {
			switch curside.Side {
			case 2:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val <= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 1
					//dpr("vai", i, "curside", curside)
				}
			case 1:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val >= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 2
					//dpr("vai", i, "new curside", curside)
				}
			default:
				ppr("不可能没有边类型:", curside.Side)
			}
		}
		if i == len(pcmvals)-1 {
			sides = append(sides, curside)
		}
	}
	pts := []Point{}
	sampn := 0
	for _, si := range sides {
		switch si.Side {
		case 1:
			// pt := Point{}
			// pt.X = float64(sampn)
			// pt.Y = float64(si.Val)
			// pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		case 2:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		default:
			//ppr("error")
		}
	}
	num := int(f8(outsamplerate) * (f8(len(pcmvals)) * f8(1) / f8(insamplerate)))
	amppts, _ := BSplineFitP(pts, 3, num)
	for _, am := range amppts {
		amp = append(amp, float32(am.Y)/32767)
	}
	return amp
}

func PcmAmpsDown(pcmvals []int16, insamplerate, outsamplerate int) (amp []float32) {
	//最好保存中间一段特征, 连发音识别更好;
	type WavPoint struct {
		Val  int16
		Side int8
		Pts  []*WavPoint
	}
	var curside *WavPoint
	var sides []*WavPoint
	for i := 0; i < len(pcmvals); i += 1 {
		va := pcmvals[i]
		vp := &WavPoint{Val: va}
		//dpr("vai", vai, "sidepoint", va)
		if curside == nil {
			vp.Side = 0
			curside = vp
		} else if curside.Side == 0 {
			if vp.Val > curside.Val {
				curside.Side = 1
			} else {
				curside.Side = 2
			}
			curside.Pts = append(curside.Pts, vp)
		} else {
			switch curside.Side {
			case 2:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val <= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 1
					//dpr("vai", i, "curside", curside)
				}
			case 1:
				var curpt *WavPoint
				if len(curside.Pts) > 0 {
					curpt = curside.Pts[len(curside.Pts)-1]
				} else {
					curpt = curside
				}
				if vp.Val >= curpt.Val {
					curside.Pts = append(curside.Pts, vp)
				} else {
					sides = append(sides, curside)
					curside = vp
					curside.Side = 2
					//dpr("vai", i, "new curside", curside)
				}
			default:
				ppr("不可能没有边类型:", curside.Side)
			}
		}
		if i == len(pcmvals)-1 {
			sides = append(sides, curside)
		}
	}
	pts := []Point{}
	sampn := 0
	for _, si := range sides {
		switch si.Side {
		case 1:
			pt := Point{}
			pt.X = float64(sampn)
			pt.Y = float64(si.Val)
			pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		case 2:
			// pt := Point{}
			// pt.X = float64(sampn)
			// pt.Y = float64(si.Val)
			// pts = append(pts, pt)
			sampn += 1 + len(si.Pts)
		default:
			//ppr("error")
		}
	}
	num := int(f8(outsamplerate) * (f8(len(pcmvals)) * f8(1) / f8(insamplerate)))
	amppts, _ := BSplineFitP(pts, 3, num)
	for _, am := range amppts {
		amp = append(amp, float32(am.Y)/32767)
	}
	return amp
}

// PcmFreqAmp 音频频率分量结构
type PcmFreqAmp struct {
	Frequency float64 // 频率(Hz)
	Amplitude float64 // 幅值(归一化后)
}

// ExtractAudioAllFrequencies 从PCM音频数据提取所有有效频率
// 参数:
//
//	pcmData: 16bit单声道PCM数据(int16切片)
//	sampleRate: 音频采样频率(Hz)
//	threshold: 幅值阈值(0~1, 过滤噪声, 建议0.05)
//
// 返回:
//
//	[]PcmFreqAmp: 所有有效频率分量(按幅值降序)
//	error: 错误信息
func PcmFreqs(pcmData []int16, sampleRate int, threshold float64) (freqamp []PcmFreqAmp, er error) {
	// 1. 输入校验
	if len(pcmData) == 0 {
		return nil, fmt.Errorf("pcm数据不能为空")
	}
	if sampleRate <= 0 {
		return nil, fmt.Errorf("采样频率必须大于0")
	}
	if threshold < 0 || threshold > 1 {
		return nil, fmt.Errorf("阈值需在0~1之间")
	}

	// 2. 预处理: 16bit PCM转归一化float64
	n := len(pcmData)
	floatData := make([]float64, n)
	for i := 0; i < n; i++ {
		// 16bit PCM范围: -32768~32767, 归一化到-1~1
		floatData[i] = float64(pcmData[i]) / 32768.0
	}

	// 3. 补零到最近的2的幂, 提升FFT效率
	fftLen := 1
	for fftLen < n {
		fftLen <<= 1
	}
	fft := fourier.NewFFT(fftLen)

	// 4. 构造复数输入(虚部为0)
	complexData1 := make([]float64, fftLen)
	for i := 0; i < n; i++ {
		complexData1[i] = floatData[i]
	}

	// 5. 执行FFT变换
	complexData := fft.Coefficients(nil, complexData1)

	// 6. 计算频率和幅值, 提取有效分量
	halfLen := fftLen / 2
	var components []PcmFreqAmp
	maxAmp := 0.0

	// 遍历前半段频率(奈奎斯特频率内)
	for k := 0; k < halfLen; k++ {
		// 计算幅值: 2*|X[k]|/N (k=0直流分量除外, 此处简化统一计算)
		amp := 2 * math.Abs(real(complexData[k])) / float64(fftLen)
		// 计算对应频率
		freq := float64(k) * float64(sampleRate) / float64(fftLen)

		// 记录最大幅值(用于阈值过滤)
		if amp > maxAmp {
			maxAmp = amp
		}
		components = append(components, PcmFreqAmp{
			Frequency: freq,
			Amplitude: amp,
		})
	}

	// 7. 过滤低幅值噪声, 按幅值降序排序
	var result []PcmFreqAmp
	for _, comp := range components {
		if comp.Amplitude >= maxAmp*threshold && comp.Frequency > 0 {
			result = append(result, comp)
		}
	}
	// 冒泡排序(降序)
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].Amplitude > result[i].Amplitude {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result, nil
}

// PcmResample 线性插值重采样 16bit 单声道 PCM
// inData: 输入 PCM 数据
// inSampleRate: 输入采样率;如果是重新放样=len(inData)*outSampleRate/len(outpcm)
// outSampleRate: 输出采样率
// 返回: 重采样后的 PCM 数据
func PcmResample(inData []int16, inSampleRate, outSampleRate int) (outpcm []int16) {
	if inSampleRate == outSampleRate {
		return inData
	}

	// 计算重采样比例
	ratio := float64(inSampleRate) / float64(outSampleRate)
	outLen := int(float64(len(inData)) / ratio)
	outData := make([]int16, outLen)

	for i := 0; i < outLen; i++ {
		// 计算在原数据中的位置
		pos := float64(i) * ratio
		// 取整数部分和小数部分
		idx := int(pos)
		frac := pos - float64(idx)

		if idx >= len(inData)-1 {
			outData[i] = inData[len(inData)-1]
			continue
		}

		// 线性插值计算采样值
		val := (1-frac)*float64(inData[idx]) + frac*float64(inData[idx+1])
		outData[i] = int16(val)
	}

	return outData
}

func Pcmz(pcm []int16) (pvo []byte) {
	for _, pc := range pcm {
		pvo = append(pvo, u2lez(pc)...)
	}
	return pvo
}

func zPcm(pcmz []byte) (pcm []int16) {
	for i := 0; i < len(pcmz); i += 2 {
		pcm = append(pcm, i2(zleu2(pcmz[i:i+2])))
	}
	return pcm
}

func FreqsSimilar(freqamp []PcmFreqAmp) (newfreqamp []PcmFreqAmp) {
	sumitems := make(map[float64][]float64) //sum items
	for _, fa := range freqamp {
		sumitems[fa.Frequency] = []float64{fa.Amplitude, 1}
	}
	for {
		bchange := false
		sumitems3 := make(map[float64][]float64) //sum items
		did := make(map[float64]bool)
		for sum, items := range sumitems {
			if did[sum] {
				continue
			}
			avg := sum / items[1]
			did[sum] = true
			for sum1, items1 := range sumitems {
				if sum1 == sum {
					continue
				}
				avg1 := sum1 / items1[1]
				if avg >= avg1-avg1*10/100 && avg <= avg1+avg1*10/100 {
					did[sum1] = true
					items[1] += items1[1]
					sum += sum1
					if items1[0] > items[0] {
						items[0] = items1[0]
					}
					avg = sum / items[1]
					bchange = true
				}
			}
			sumitems3[sum] = []float64{items[0], items[1]}
		}
		//dpr("sumitems3", sumitems3)
		clear(sumitems)
		for k, v := range sumitems3 {
			sumitems[k] = v
		}
		if bchange == false {
			break
		}
	}
	fftreco := []PcmFreqAmp{}
	for sum, items := range sumitems {
		fftreco = append(fftreco, PcmFreqAmp{Frequency: float64(sum) / items[1], Amplitude: f8(items[0])})
	}
	return fftreco
}

// 全局常量：音频基础参数
const (
	PCM16Max = 32767.0
	PCM16Min = -32768.0
)

// NotchFilter 二阶IIR陷波滤波器结构体（存储系数和延迟缓存）
type NotchFilter struct {
	// 滤波器系数
	a0, a1, a2 float64
	b1, b2     float64
	// 延迟缓存：x[n-1], x[n-2], y[n-1], y[n-2]
	x1, x2, y1, y2 float64
}

// NewNotchFilter 创建陷波滤波器实例
// fs: 采样率(Hz), f0: 待滤除的中心频率(Hz), Q: 品质因数（越大，滤波越精准）
func NewNotchFilter(fs, f0, Q float64) *NotchFilter {
	nf := &NotchFilter{}
	if fs <= 0 || f0 <= 0 || f0 >= fs/2 || Q <= 0 {
		return nf // 参数非法，返回空滤波器
	}

	// 计算核心参数
	omega0 := 2 * math.Pi * f0 / fs // 归一化角频率
	tanOmega := math.Tan(omega0 / 2)
	alpha := tanOmega / Q

	// 计算滤波器系数
	nf.a0 = 1.0
	nf.a1 = -2 * math.Cos(omega0)
	nf.a2 = 1.0
	nf.b1 = -2 * math.Cos(omega0) / (1 + alpha)
	nf.b2 = (1 - alpha) / (1 + alpha)

	return nf
}

// Process 单样本滤波（流式处理，逐点计算，适合实时音频）
// x: 当前输入样本（归一化到[-1,1]的float64）
// 返回：滤波后的输出样本（归一化到[-1,1]）
func (nf *NotchFilter) Process(x float64) float64 {
	// 二阶IIR差分方程：y[n] = a0x[n] +a1x[n-1]+a2x[n-2] -b1y[n-1] -b2y[n-2]
	y := nf.a0*x + nf.a1*nf.x1 + nf.a2*nf.x2 - nf.b1*nf.y1 - nf.b2*nf.y2

	// 更新延迟缓存：后移一位
	nf.x2 = nf.x1
	nf.x1 = x
	nf.y2 = nf.y1
	nf.y1 = y

	return y
}

// ProcessPCM 处理16bit单声道PCM数据（批量滤波，适合离线音频）
// pcm: 原始16bit PCM数据
// 返回：滤波后的16bit PCM数据
func (nf *NotchFilter) ProcessPCM(pcm []int16) []int16 {
	if len(pcm) == 0 {
		return nil
	}
	out := make([]int16, len(pcm))
	for i, val := range pcm {
		// 16bit PCM转归一化float64（[-1,1]）
		x := float64(val) / PCM16Max
		// 滤波
		y := nf.Process(x)
		// 限幅+转回16bit PCM
		if y > 1.0 {
			y = 1.0
		} else if y < -1.0 {
			y = -1.0
		}
		out[i] = int16(y * PCM16Max)
	}
	return out
}

// 滤除PCM种指定频率
// samplerate 采样率16kHz
// filtfreq 待滤除的噪声频率：50Hz工频
// Q 品质因数，越大滤波越精准
func PcmFilt1Freq(inpcm []int16, samplerate int, filtfreq, Q float64) (outpcm []int16) {
	// 1. 音频参数
	//duration := f8(len(pcmvals))*(1.0/f8(samplerate)) // 音频时长1秒
	//pointNum := int(samplerate * duration)

	// 2. 创建陷波滤波器
	notchFilter := NewNotchFilter(f8(samplerate), f8(filtfreq), Q)
	if notchFilter.a0 == 0 {
		wpr("滤波器参数非法")
		return nil
	}

	// // 3. 生成测试信号：200Hz有效信号 + 50Hz噪声（模拟发动机工频干扰）
	// rawPCM := make([]int16, pointNum)
	// for i := 0; i < pointNum; i++ {
	// 	t := float64(i) / fs
	// 	usefulSignal := 0.5 * math.Sin(2*math.Pi*200*t) // 200Hz有效信号
	// 	noiseSignal := 0.3 * math.Sin(2*math.Pi*50*t)   // 50Hz噪声信号
	// 	total := usefulSignal + noiseSignal
	// 	rawPCM[i] = int16(total * PCM16Max)
	// }

	// 4. 滤除50Hz噪声
	denoisedPCM := notchFilter.ProcessPCM(inpcm)
	return denoisedPCM
}

// BandPassFilter 二阶IIR带通滤波器（实时流式处理）
// 仅保留[FL, FH]频段的信号，滤除所有频段外的频率
type BandPassFilter struct {
	fs, fl, fh, Q float64 // 采样率、通带下限、通带上限、品质因数
	a0, a1, a2    float64 // 输入系数
	b1, b2        float64 // 输出系数
	x1, x2        float64 // 输入延迟缓存
	y1, y2        float64 // 输出延迟缓存
	initialized   bool    // 初始化标记
}

// NewBandPassFilter 创建带通滤波器实例
// fs: 采样率(Hz)
// fl: 通带下限频率(Hz)，必须>0且<fh
// fh: 通带上限频率(Hz)，必须<fs/2（奈奎斯特频率）
// Q: 品质因数，Q越大通带越窄，推荐0.5~5.0
func NewBandPassFilter(fs, fl, fh, Q float64) *BandPassFilter {
	bpf := &BandPassFilter{
		fs: fs,
		fl: fl,
		fh: fh,
		Q:  Q,
	}
	// 参数合法性校验
	if fs <= 0 || fl <= 0 || fh >= fs/2 || fl >= fh || Q <= 0 {
		return bpf
	}
	// 计算滤波器系数
	bpf.calcCoefficients()
	bpf.initialized = true
	return bpf
}

// calcCoefficients 计算二阶IIR带通滤波器核心系数
func (bpf *BandPassFilter) calcCoefficients() {
	// 归一化角频率
	omegaL := 2 * math.Pi * bpf.fl / bpf.fs
	omegaH := 2 * math.Pi * bpf.fh / bpf.fs
	omega0 := math.Sqrt(omegaL * omegaH) // 中心角频率
	bandwidth := omegaH - omegaL         // 带宽
	alpha := math.Sin(bandwidth) / (2 * bpf.Q)

	// 计算系数
	cos0 := math.Cos(omega0)
	bpf.a0 = alpha
	bpf.a1 = 0
	bpf.a2 = -alpha
	bpf.b1 = -2 * cos0
	bpf.b2 = 1 - alpha
}

// Reset 重置滤波器延迟缓存，处理新信号流时调用
func (bpf *BandPassFilter) Reset() {
	bpf.x1, bpf.x2 = 0, 0
	bpf.y1, bpf.y2 = 0, 0
}

// ProcessSample 流式处理单个样本（输入：归一化[-1,1]的float64）
// 适合实时音频流（麦克风/传感器实时采集）
func (bpf *BandPassFilter) ProcessSample(x float64) float64 {
	if !bpf.initialized {
		return x
	}
	// 二阶IIR带通核心差分方程
	y := bpf.a0*x + bpf.a1*bpf.x1 + bpf.a2*bpf.x2 - bpf.b1*bpf.y1 - bpf.b2*bpf.y2

	// 更新延迟缓存（后移一位）
	bpf.x2 = bpf.x1
	bpf.x1 = x
	bpf.y2 = bpf.y1
	bpf.y1 = y

	return y
}

// ProcessPCM16 批量处理16bit单声道PCM数据，返回滤波后的PCM数据
func (bpf *BandPassFilter) ProcessPCM16(pcm []int16) []int16 {
	if len(pcm) == 0 || !bpf.initialized {
		return pcm
	}
	out := make([]int16, len(pcm))
	bpf.Reset() // 处理新数据前重置缓存
	for i, val := range pcm {
		// 16bit PCM转归一化float64
		x := float64(val) / PCM16Max
		// 带通滤波
		y := bpf.ProcessSample(x)
		// 限幅防止溢出，转回PCM16
		y = math.Max(math.Min(y, 1.0), -1.0)
		out[i] = int16(y * PCM16Max)
	}
	return out
}

// FreqDomainBandPass 频域带通滤波（高精度离线处理）
// 仅保留[fl, fh]频段，滤除所有频段外的频率，精度高于IIR
// pcm: 原始16bit PCM数据
// fs: 采样率
// fl: 通带下限
// fh: 通带上限
func FreqDomainBandPass(pcm []int16, fs, fl, fh float64) []int16 {
	if len(pcm) == 0 || fl <= 0 || fh >= fs/2 || fl >= fh {
		return pcm
	}

	// 1. PCM16转归一化float64
	floatData := make([]float64, len(pcm))
	for i, val := range pcm {
		floatData[i] = float64(val) / PCM16Max
	}

	// 2. 补零到2的幂，保证FFT效率
	fftLen := 1
	for fftLen < len(floatData) {
		fftLen <<= 1
	}
	complexData1 := make([]float64, fftLen)
	for i := range floatData {
		complexData1[i] = floatData[i]
	}

	// 3. FFT将时域转频域
	fft := fourier.NewFFT(fftLen)
	complexData := fft.Coefficients(nil, complexData1)

	// 4. 频域带通：仅保留[fl, fh]对应的频域分量，其余置0
	flIndex := int(fl * float64(fftLen) / fs) // 下限频率索引
	fhIndex := int(fh * float64(fftLen) / fs) // 上限频率索引
	// 正频率段：仅保留[flIndex, fhIndex]，其余置0
	for k := 0; k < fftLen/2; k++ {
		if k < flIndex || k > fhIndex {
			complexData[k] = 0
		}
	}
	// 负频率段（共轭对称）：仅保留对应区间，其余置0
	for k := fftLen / 2; k < fftLen; k++ {
		mirrorK := fftLen - k
		if mirrorK < flIndex || mirrorK > fhIndex {
			if k < len(complexData) {
				complexData[k] = 0
			}
		}
	}

	// 5. IFFT频域转回时域
	complexData2 := fft.Sequence(nil, complexData)

	// 6. 还原时域数据并归一化
	for i := range floatData {
		floatData[i] = complexData2[i] / float64(fftLen)
	}

	// 7. float64转回PCM16
	out := make([]int16, len(pcm))
	for i, val := range floatData {
		val = math.Max(math.Min(val, 1.0), -1.0)
		out[i] = int16(val * PCM16Max)
	}
	return out
}

func Ilmin(vs ...int) int {
	min := Imin
	for _, v := range vs {
		if v > min {
			min = v
		}
	}
	return min
}

// 按照带宽滤波
// samplerate 采样率16kHz（语音处理标准）
// freqlow 通带下限：300Hz
// freqhi 通带上限：3400Hz
// Q 品质因数=1.0
func PcmFiltBand(inpcm []int16, samplerate int, freqlow, freqhigh, Q float64) (outpcm []int16) {
	// 核心参数配置（人声带通滤波）
	//duration := f8(len(pcmvals))*(1.0/f8(samplerate)) // 测试信号时长1秒
	//pointNum := int(f8(samplerate) * duration)

	// // 生成带噪测试信号：2000Hz人声核心信号 + 50Hz低频噪声 + 5000Hz高频噪声
	// rawPCM := make([]int16, pointNum)
	// for i := 0; i < pointNum; i++ {
	// 	t := float64(i) / fs
	// 	usefulSignal := 0.5 * math.Sin(2*math.Pi*2000*t)  // 2000Hz有效人声
	// 	lowFreqNoise := 0.2 * math.Sin(2*math.Pi*50*t)    // 50Hz低频噪声（被滤除）
	// 	highFreqNoise := 0.2 * math.Sin(2*math.Pi*5000*t) //5000Hz高频噪声（被滤除）
	// 	total := usefulSignal + lowFreqNoise + highFreqNoise
	// 	rawPCM[i] = int16(total * PCM16Max)
	// }
	// fmt.Printf("原始带噪PCM数据长度：%d\n", len(rawPCM))

	// 场景1：实时流式带通滤波（IIR，适合麦克风实时输入）
	//bpf := NewBandPassFilter(samplerate, freqlow, freqhigh, Q)
	//denoisedIIR := bpf.ProcessPCM16(inpcm)
	//fmt.Println("IIR实时带通滤波完成，已滤除300Hz以下和3400Hz以上频率")

	// 场景2：频域高精度带通滤波（离线，适合音频文件处理）
	denoisedFreq := FreqDomainBandPass(inpcm, f8(samplerate), freqlow, freqhigh)
	fmt.Println("频域高精度带通滤波完成")
	return denoisedFreq
}

// LinearFit 线性拟合，输入x、y点集，返回斜率k、截距b
func LinearFit(x, y []float64) (k, b float64, err error) {
	n := len(x)
	if n != len(y) || n < 2 {
		return 0, 0, fmt.Errorf("x和y长度需相等且不少于2")
	}

	var sumX, sumY, sumXY, sumX2 float64
	for i := 0; i < n; i++ {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
	}

	denominator := float64(n)*sumX2 - sumX*sumX
	if math.Abs(denominator) < 1e-10 {
		return 0, 0, fmt.Errorf("x点集近似重合，无法拟合")
	}

	k = (float64(n)*sumXY - sumX*sumY) / denominator
	b = (sumY*sumX2 - sumX*sumXY) / denominator
	return k, b, nil
}

// PolyFit 多项式拟合，输入x、y点集和多项式阶数order，返回系数切片a（a[0]是常数项）
func PolyFit(x, y []float64, order int) ([]float64, error) {
	n := len(x)
	if n != len(y) || n < order+1 || order < 1 {
		return nil, fmt.Errorf("x、y长度需≥order+1，且order≥1")
	}
	// 构建增广矩阵
	m := order + 1
	mat := make([][]float64, m)
	for i := range mat {
		mat[i] = make([]float64, m+1)
	}
	// 计算矩阵元素
	for i := 0; i < m; i++ {
		for j := 0; j < m; j++ {
			for k := 0; k < n; k++ {
				mat[i][j] += math.Pow(x[k], float64(i+j))
			}
		}
		for k := 0; k < n; k++ {
			mat[i][m] += y[k] * math.Pow(x[k], float64(i))
		}
	}
	// 高斯消元求解线性方程组
	coeff := gaussElimination(mat)
	return coeff, nil
}

// gaussElimination 高斯消元法解线性方程组 Ax = B
func gaussElimination(mat [][]float64) []float64 {
	m := len(mat)
	for i := 0; i < m; i++ {
		// 找主元
		pivot := i
		for j := i; j < m; j++ {
			if math.Abs(mat[j][i]) > math.Abs(mat[pivot][i]) {
				pivot = j
			}
		}
		mat[i], mat[pivot] = mat[pivot], mat[i]
		// 归一化主元行
		div := mat[i][i]
		for j := i; j <= m; j++ {
			mat[i][j] /= div
		}

		// 消去其他行
		for j := 0; j < m; j++ {
			if j != i && math.Abs(mat[j][i]) > 1e-10 {
				factor := mat[j][i]
				for k := i; k <= m; k++ {
					mat[j][k] -= factor * mat[i][k]
				}
			}
		}
	}
	// 提取系数
	coeff := make([]float64, m)
	for i := 0; i < m; i++ {
		coeff[i] = mat[i][m]
	}
	return coeff
}

func ndd(n any) i1 {
	switch a := n.(type) {
	case int:
		return i1(a)
	case int8:
		return i1(a)
	case int16:
		return i1(a)
	case int32:
		return i1(a)
	case int64:
		return i1(a)
	case uint:
		return i1(a)
	case uint8:
		return i1(a)
	case uint16:
		return i1(a)
	case uint32:
		return i1(a)
	case uint64:
		return i1(a)
	case float32:
		return i1(a)
	case float64:
		return i1(a)
	case bool:
		if a {
			return i1(1)
		}
	case string:
		switch a {
		case "true":
			return i1(1)
		case "false":
			return i1(0)
		default:
			return sdd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return i1(1)
		case "false":
			return i1(0)
		default:
			return zdd(a)
		}
	}
	return 0
}

func nd2(n any) i2 {
	switch a := n.(type) {
	case int:
		return i2(a)
	case int8:
		return i2(a)
	case int16:
		return i2(a)
	case int32:
		return i2(a)
	case int64:
		return i2(a)
	case uint:
		return i2(a)
	case uint8:
		return i2(a)
	case uint16:
		return i2(a)
	case uint32:
		return i2(a)
	case uint64:
		return i2(a)
	case float32:
		return i2(a)
	case float64:
		return i2(a)
	case bool:
		if a {
			return i2(1)
		}
	case string:
		switch a {
		case "true":
			return i2(1)
		case "false":
			return i2(0)
		default:
			sd2(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return i2(1)
		case "false":
			return i2(0)
		default:
			zd2(a)
		}
	}
	return 0
}

func nd4(n any) i4 {
	switch a := n.(type) {
	case int:
		return i4(a)
	case int8:
		return i4(a)
	case int16:
		return i4(a)
	case int32:
		return i4(a)
	case int64:
		return i4(a)
	case uint:
		return i4(a)
	case uint8:
		return i4(a)
	case uint16:
		return i4(a)
	case uint32:
		return i4(a)
	case uint64:
		return i4(a)
	case float32:
		return i4(a)
	case float64:
		return i4(a)
	case bool:
		if a {
			return i4(1)
		}
	case string:
		switch a {
		case "true":
			return i4(1)
		case "false":
			return i4(0)
		default:
			sd4(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return i4(1)
		case "false":
			return i4(0)
		default:
			zd4(a)
		}
	}
	return 0
}

func nd(n any) i8 {
	switch a := n.(type) {
	case int:
		return i8(a)
	case int8:
		return i8(a)
	case int16:
		return i8(a)
	case int32:
		return i8(a)
	case int64:
		return i8(a)
	case uint:
		return i8(a)
	case uint8:
		return i8(a)
	case uint16:
		return i8(a)
	case uint32:
		return i8(a)
	case uint64:
		return i8(a)
	case float32:
		return i8(a)
	case float64:
		return i8(a)
	case bool:
		if a {
			return i8(1)
		}
	case string:
		switch a {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			sd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			zd(a)
		}
	}
	return 0
}

func nuu(n any) u1 {
	switch a := n.(type) {
	case int:
		return u1(a)
	case int8:
		return u1(a)
	case int16:
		return u1(a)
	case int32:
		return u1(a)
	case int64:
		return u1(a)
	case uint:
		return u1(a)
	case uint8:
		return u1(a)
	case uint16:
		return u1(a)
	case uint32:
		return u1(a)
	case uint64:
		return u1(a)
	case float32:
		return u1(a)
	case float64:
		return u1(a)
	case bool:
		if a {
			return u1(1)
		}
	case string:
		switch a {
		case "true":
			return u1(1)
		case "false":
			return u1(0)
		default:
			suu(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u1(1)
		case "false":
			return u1(0)
		default:
			zuu(a)
		}
	}
	return 0
}

func nu2(n any) u2 {
	switch a := n.(type) {
	case int:
		return u2(a)
	case int8:
		return u2(a)
	case int16:
		return u2(a)
	case int32:
		return u2(a)
	case int64:
		return u2(a)
	case uint:
		return u2(a)
	case uint8:
		return u2(a)
	case uint16:
		return u2(a)
	case uint32:
		return u2(a)
	case uint64:
		return u2(a)
	case float32:
		return u2(a)
	case float64:
		return u2(a)
	case bool:
		if a {
			return u2(1)
		}
	case string:
		switch a {
		case "true":
			return u2(1)
		case "false":
			return u2(0)
		default:
			su2(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u2(1)
		case "false":
			return u2(0)
		default:
			zu2(a)
		}
	}
	return 0
}

func nu4(n any) u4 {
	switch a := n.(type) {
	case int:
		return u4(a)
	case int8:
		return u4(a)
	case int16:
		return u4(a)
	case int32:
		return u4(a)
	case int64:
		return u4(a)
	case uint:
		return u4(a)
	case uint8:
		return u4(a)
	case uint16:
		return u4(a)
	case uint32:
		return u4(a)
	case uint64:
		return u4(a)
	case float32:
		return u4(a)
	case float64:
		return u4(a)
	case bool:
		if a {
			return u4(1)
		}
	case string:
		switch a {
		case "true":
			return u4(1)
		case "false":
			return u4(0)
		default:
			su4(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u4(1)
		case "false":
			return u4(0)
		default:
			zu4(a)
		}
	}
	return 0
}

func nu(n any) u8 {
	switch a := n.(type) {
	case int:
		return u8(a)
	case int8:
		return u8(a)
	case int16:
		return u8(a)
	case int32:
		return u8(a)
	case int64:
		return u8(a)
	case uint:
		return u8(a)
	case uint8:
		return u8(a)
	case uint16:
		return u8(a)
	case uint32:
		return u8(a)
	case uint64:
		return u8(a)
	case float32:
		return u8(a)
	case float64:
		return u8(a)
	case bool:
		if a {
			return u8(1)
		}
	case string:
		switch a {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			su(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			zu(a)
		}
	}
	return 0
}

func nF(n any) f8 {
	switch a := n.(type) {
	case int:
		return f8(a)
	case int8:
		return f8(a)
	case int16:
		return f8(a)
	case int32:
		return f8(a)
	case int64:
		return f8(a)
	case uint:
		return f8(a)
	case uint8:
		return f8(a)
	case uint16:
		return f8(a)
	case uint32:
		return f8(a)
	case uint64:
		return f8(a)
	case float32:
		return f8(a)
	case float64:
		return f8(a)
	case bool:
		if a {
			return f8(1)
		}
	case string:
		switch a {
		case "true":
			return f8(1)
		case "false":
			return f8(0)
		default:
			sf(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return f8(1)
		case "false":
			return f8(0)
		default:
			zf(a)
		}
	}
	return 0
}

func nf4(n any) f4 {
	switch a := n.(type) {
	case int:
		return f4(a)
	case int8:
		return f4(a)
	case int16:
		return f4(a)
	case int32:
		return f4(a)
	case int64:
		return f4(a)
	case uint:
		return f4(a)
	case uint8:
		return f4(a)
	case uint16:
		return f4(a)
	case uint32:
		return f4(a)
	case uint64:
		return f4(a)
	case float32:
		return f4(a)
	case float64:
		return f4(a)
	case bool:
		if a {
			return f4(1)
		}
	case string:
		switch a {
		case "true":
			return f4(1)
		case "false":
			return f4(0)
		default:
			sf4(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return f4(1)
		case "false":
			return f4(0)
		default:
			zf4(a)
		}
	}
	return 0
}

func nddd(n any) i8 {
	switch a := n.(type) {
	case int:
		return i8(i1(a))
	case int8:
		return i8(i1(a))
	case int16:
		return i8(i1(a))
	case int32:
		return i8(i1(a))
	case int64:
		return i8(i1(a))
	case uint:
		return i8(i1(a))
	case uint8:
		return i8(i1(a))
	case uint16:
		return i8(i1(a))
	case uint32:
		return i8(i1(a))
	case uint64:
		return i8(i1(a))
	case float32:
		return i8(i1(a))
	case float64:
		return i8(i1(a))
	case bool:
		if a {
			return i8(1)
		}
	case string:
		switch a {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			sd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			zd(a)
		}
	}
	return 0
}

func nd2d(n any) i8 {
	switch a := n.(type) {
	case int:
		return i8(i2(a))
	case int8:
		return i8(i2(a))
	case int16:
		return i8(i2(a))
	case int32:
		return i8(i2(a))
	case int64:
		return i8(i2(a))
	case uint:
		return i8(i2(a))
	case uint8:
		return i8(i2(a))
	case uint16:
		return i8(i2(a))
	case uint32:
		return i8(i2(a))
	case uint64:
		return i8(i2(a))
	case float32:
		return i8(i2(a))
	case float64:
		return i8(i2(a))
	case bool:
		if a {
			return i8(1)
		}
	case string:
		switch a {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			sd(a)
		}
	case []byte:
		switch s(a) {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			zd(a)
		}
	}
	return 0
}

func nd4d(n any) i8 {
	switch a := n.(type) {
	case int:
		return i8(i4(a))
	case int8:
		return i8(i4(a))
	case int16:
		return i8(i4(a))
	case int32:
		return i8(i4(a))
	case int64:
		return i8(i4(a))
	case uint:
		return i8(i4(a))
	case uint8:
		return i8(i4(a))
	case uint16:
		return i8(i4(a))
	case uint32:
		return i8(i4(a))
	case uint64:
		return i8(i4(a))
	case float32:
		return i8(i4(a))
	case float64:
		return i8(i4(a))
	case bool:
		if a {
			return i8(1)
		}
	case string:
		switch a {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			return i8(sd4(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return i8(1)
		case "false":
			return i8(0)
		default:
			return i8(zd4(a))
		}
	}
	return 0
}

func nuuu(n any) u8 {
	switch a := n.(type) {
	case int:
		return u8(u1(a))
	case int8:
		return u8(u1(a))
	case int16:
		return u8(u1(a))
	case int32:
		return u8(u1(a))
	case int64:
		return u8(u1(a))
	case uint:
		return u8(u1(a))
	case uint8:
		return u8(u1(a))
	case uint16:
		return u8(u1(a))
	case uint32:
		return u8(u1(a))
	case uint64:
		return u8(u1(a))
	case float32:
		return u8(u1(a))
	case float64:
		return u8(u1(a))
	case bool:
		if a {
			return u8(1)
		}
	case string:
		switch a {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			return u8(suu(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			return u8(zuu(a))
		}
	}
	return 0
}

func nu2u(n any) u8 {
	switch a := n.(type) {
	case int:
		return u8(u2(a))
	case int8:
		return u8(u2(a))
	case int16:
		return u8(u2(a))
	case int32:
		return u8(u2(a))
	case int64:
		return u8(u2(a))
	case uint:
		return u8(u2(a))
	case uint8:
		return u8(u2(a))
	case uint16:
		return u8(u2(a))
	case uint32:
		return u8(u2(a))
	case uint64:
		return u8(u2(a))
	case float32:
		return u8(u2(a))
	case float64:
		return u8(u2(a))
	case bool:
		if a {
			return u8(1)
		}
	case string:
		switch a {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			return u8(su2(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			return u8(zu2(a))
		}
	}
	return 0
}

func nu4u(n any) u8 {
	switch a := n.(type) {
	case int:
		return u8(u4(a))
	case int8:
		return u8(u4(a))
	case int16:
		return u8(u4(a))
	case int32:
		return u8(u4(a))
	case int64:
		return u8(u4(a))
	case uint:
		return u8(u4(a))
	case uint8:
		return u8(u4(a))
	case uint16:
		return u8(u4(a))
	case uint32:
		return u8(u4(a))
	case uint64:
		return u8(u4(a))
	case float32:
		return u8(u4(a))
	case float64:
		return u8(u4(a))
	case bool:
		if a {
			return u8(1)
		}
	case string:
		switch a {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			return u8(su4(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return u8(1)
		case "false":
			return u8(0)
		default:
			return u8(zu4(a))
		}
	}
	return 0
}

func nf4f(n any) f8 {
	switch a := n.(type) {
	case int:
		return f8(f4(a))
	case int8:
		return f8(f4(a))
	case int16:
		return f8(f4(a))
	case int32:
		return f8(f4(a))
	case int64:
		return f8(f4(a))
	case uint:
		return f8(f4(a))
	case uint8:
		return f8(f4(a))
	case uint16:
		return f8(f4(a))
	case uint32:
		return f8(f4(a))
	case uint64:
		return f8(f4(a))
	case float32:
		return f8(f4(a))
	case float64:
		return f8(f4(a))
	case bool:
		if a {
			return f8(1)
		}
	case string:
		switch a {
		case "true":
			return f8(1)
		case "false":
			return f8(0)
		default:
			return f8(sf4(a))
		}
	case []byte:
		switch s(a) {
		case "true":
			return f8(1)
		case "false":
			return f8(0)
		default:
			return f8(zf4(a))
		}
	}
	return 0
}

// I comma sep bytes
func Iscz(i []int) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, Is(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func Iscs(i []int) (out s) {
	return s(Iscz(i))
}
func csI(a s) (i []int) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sI(v))
	}
	return i
}
func ddscz(i []int8) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, dds(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func ddscs(i []int8) (out s) {
	return s(ddscz(i))
}
func csdds(a s) (i []int8) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sdd(v))
	}
	return i
}
func d2scz(i []int16) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, d2s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func d2scs(i []int16) (out s) {
	return s(d2scz(i))
}
func csd2s(a s) (i []int16) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sd2(v))
	}
	return i
}
func d4scz(i []int32) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, d4s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func d4scs(i []int32) (out s) {
	return s(d4scz(i))
}
func csd4s(a s) (i []int32) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sd4(v))
	}
	return i
}
func dscz(i []int64) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, ds(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func dscs(i []int64) (out s) {
	return s(dscz(i))
}
func csds(a s) (i []int64) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sd(v))
	}
	return i
}
func Uscz(i []uint) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, Us(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func Uscs(i []uint) (out s) {
	return s(Uscz(i))
}
func csUs(a s) (i []uint) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sU(v))
	}
	return i
}

// bytes to comma seporate bytes
func uuscz(i []uint8) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, uus(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func uuscs(i []uint8) (out s) {
	return s(uuscz(i))
}

// comma seporate byte value string to bytes
func csuus(a s) (i []uint8) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, suu(v))
	}
	return i
}

// uint16s to comman seporate bytes
func u2scz(i []uint16) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, u2s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func u2scs(i []uint16) (out s) {
	return s(u2scz(i))
}

// comma seporate uint16 string to uint16s
func csu2s(a s) (i []uint16) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, su2(v))
	}
	return i
}

// uint32s to comma seporate bytes
func u4scz(i []uint32) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, u4s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func u4scs(i []uint32) (out s) {
	return s(u4scz(i))
}

// comma seporate uint32 string to uint32s
func csu4s(a s) (i []uint32) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, su4(v))
	}
	return i
}

// uint64s to comma seporate uint64s string
func uscz(i []uint64) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, us(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func uscs(i []uint64) (out s) {
	return s(uscz(i))
}

// comma seporate uint64 string to uint64s
func csus(a s) (i []uint64) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, su(v))
	}
	return i

}

// float32s to comma seporate float32s string
func f4scz(i []float32) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, f4s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func f4scs(i []float32) (out s) {
	return s(f4scz(i))
}

// comma seporate float32s string to float32
func csf4s(a s) (i []float32) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sf4(v))
	}
	return i
}

// float64s to comma seporate float64s string
func fscz(i []float64) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, Fs(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func fscs(i []float64) (out s) {
	return s(fscz(i))
}

// comma seporate float64s string to float64s
func csfs(a s) (i []float64) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sf(v))
	}
	return i
}
func boscz(i []bool) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, bos(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func boscs(i []bool) (out s) {
	return s(boscz(i))
}
func csbos(a s) (i []bool) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, sbo(v))
	}
	return i
}
func sscz(i []s) (out U1) {
	b := U1{}
	for n, v := range i {
		b = append(b, s(v)...)
		if n != len(i)-1 {
			b = append(b, ',')
		}
	}
	return b
}
func sscs(i []string) (out s) {
	return s(sscz(i))
}
func csss(a s) (i []string) {
	vs := ssp(a, ",")
	for _, v := range vs {
		i = append(i, v)
	}
	return i
}

func tystr(t any) string {
	switch a := t.(type) {
	case int:
		return Is(a) + "i8"
	case int8:
		return dds(a) + "i1"
	case int16:
		return d2s(a) + "i2"
	case int32:
		return d4s(a) + "i4"
	case int64:
		return ds(a) + "i8"
	case uint:
		return Us(a) + "u8"
	case uint8:
		return uus(a) + "u1"
	case uint16:
		return u2s(a) + "u2"
	case uint32:
		return u4s(a) + "u4"
	case uint64:
		return us(a) + "u8"
	case float32:
		return us(a) + "f4"
	case float64:
		return us(a) + "f8"
	case bool:
		return bos(a)
	case string:
		return "\"" + senq(a) + "\""
	case []int:
		return "i8s[" + Iscs(a) + "]"
	case []int8:
		return "i1s[" + ddscs(a) + "]"
	case []int16:
		return "i2s[" + d2scs(a) + "]"
	case []int32:
		return "i4s[" + d4scs(a) + "]"
	case []int64:
		return "i8s[" + dscs(a) + "]"
	case []uint:
		return "us[" + Uscs(a) + "]"
	case []uint8:
		return "u1s[" + uuscs(a) + "]"
	case []uint16:
		return "u2s[" + u2scs(a) + "]"
	case []uint32:
		return "u4s[" + u4scs(a) + "]"
	case []uint64:
		return "u8s[" + uscs(a) + "]"
	case []float32:
		return "f4s[" + f4scs(a) + "]"
	case []float64:
		return "u8s[" + fscs(a) + "]"
	case []bool:
		return "bos[" + boscs(a) + "]"
	case []string:
		return "strs[" + sscs(a) + "]"
	default:
		ppr("未知数据类型", tn(a))
	}
	return ""
}
func strty(a string) any {
	ty := U1{}
	i := 0
	if isd(a[0]) {
		for ; i < len(a); i += 1 {
			if isd(a[i]) {
				continue
			}
			ty = append(ty, a[i])
		}
	} else {
		for ; i < len(a); i += 1 {
			if isad(a[i]) {
				ty = append(ty, a[i])
			}
			break
		}
	}
	switch s(ty) {
	case "i1":
		return sdd(a[:i])
	case "i2":
		return sd2(a[:i])
	case "i4":
		return sd4(a[:i])
	case "i8":
		return sd(a[:i])
	case "u1":
		return suu(a[:i])
	case "u2":
		return su2(a[:i])
	case "u4":
		return su4(a[:i])
	case "u8":
		return su(a[:i])
	case "f4":
		return su(a[:i])
	case "f8":
		return su(a[:i])
	case "bo":
		return sbo(a[:i])
	case "str":
		return a[1 : len(a)-1]
	case "i1s":
		return csdds(a[i+1 : len(a)-1])
	case "i2s":
		return csd2s(a[i+1 : len(a)-1])
	case "i4s":
		return csd4s(a[i+1 : len(a)-1])
	case "i8s":
		return csds(a[i+1 : len(a)-1])
	case "u1s":
		return csuus(a[i+1 : len(a)-1])
	case "u2s":
		return csu2s(a[i+1 : len(a)-1])
	case "u4s":
		return csu4s(a[i+1 : len(a)-1])
	case "u8s":
		return csus(a[i+1 : len(a)-1])
	case "f4s":
		return csf4s(a[i+1 : len(a)-1])
	case "f8s":
		return csfs(a[i+1 : len(a)-1])
	case "bos":
		return csbos(a[i+1 : len(a)-1])
	case "strs":
		return csss(a[i+1 : len(a)-1])
	default:
		ppr("未知数据类型", a)
	}
	return nil
}

func preword(v s) s {
	v = strl(v, " \r\n\t")
	out := []rune{}
	for _, c := range v {
		if isecd(c) {
			out = append(out, c)
		}
		break
	}
	return s(out)
}

// string previous unicode char 128;
func spc128(v s) s {
	v = strs(v)
	v = sra(v, "\n", "\\n")
	v = sra(v, "\t", "\\t")
	vrune := []rune(v)
	if len(vrune) >= 128 {
		return s(vrune[:128])
	} else {
		return v
	}
}

// ListZipFiles 读取 zip 并返回内部文件列表
func ListZipFiles(zipPath string) ([]string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var files []string
	for _, zfi := range r.File {
		// 只列出文件，跳过目录
		if !zfi.FileInfo().IsDir() {
			files = append(files, zfi.Name)
		}
	}
	return files, nil
}

// GetFileContentType 获取本地文件的 Content-Type
func GetFileContentType(filePath string) (string, error) {
	fh, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer fh.Close()

	// 只需要读取前 512 字节即可判断类型
	buf := make([]byte, 512)
	n, err := fh.Read(buf)
	if err != nil {
		return "", err
	}

	// 系统自带的 MIME 类型检测
	ctype := http.DetectContentType(buf[:n])
	return ctype, nil
}

type DirElement interface {
	TypeName() string
	Name() string
	SetValue(val any) (er error)
	GetValue() (val any, er error)
	Size() int64
	Path() string
	Root() DirElement
	Parent() DirElement
}

var BlockDbHeadMark string = "wlbblockdb"

type BlockDb struct {
	path        string
	df          *os.File
	dbmaxsize   int64
	Blocksize   int64
	Endpos      int64
	Headsize    int64
	Curid       int64 //当前最大ID值;
	FreeCurAddr int64 //释放的块记录栈当前块地址;
	FreeBufPos  int64 //释放的块记录栈元素当前位置;
	AttrBits    int64 //头部属性bits,2bits:00时-结尾块,01时-有下一块地址,没有块数量,10时-有下一块地址,还cntbits 2bytes,11时-有下一块地址,还cntbits 4bytes;
	//计算出来的
	BlockDbsizeBits int64
	Headinnerend    int64 //内部头块结束位置, 后边可以加自定义内容, 加多少头快大小确定;
	AddrBits        int64 //地址占用bits;
	TwoAddrBtn      int64 //元素栈头部:AddrBits前一块地址+AddrBits下一块地址, 释放的块当前块地址FreeCurAddr;
	AttrAddrBits    int64 //链块头部:AttrBits(1bit是否有下一块+1bit是否有块数量)+38bit地址左移bocksize位数
	BlockDbCntBits  int64
	AttrAddrBknBtn  int64 //属性加地址加块数量

	freepool *BlockDbFixSizePool
	diraddr  int64
}

// blocksize规定数据库大小,文件数据库会提取分配,硬盘分区不会;
func OpenBlockDb(dbfilepath string, dbmaxsize, blocksize int64, head []byte) *BlockDb {
	b := &BlockDb{path: dbfilepath}
	if blocksize%512 != 0 {
		panic("block size error")
	}
	if dbmaxsize%blocksize != 0 {
		panic("dbmaxsize size error")
	}
	var maxsize int64
	if blocksize == 512 {
		maxsize = i8(1 << 47)
	} else if blocksize == 4096 {
		maxsize = i8(1 << 55)
	} else {
		ppr("blocksize==", blocksize, "设计上没有支持")
	}
	wpr("打开BlockDb数据库", dbfilepath, maxsize, blocksize)
	if strings.LastIndexAny(dbfilepath, "\\/") != -1 {
		e := os.MkdirAll(dbfilepath[:strings.LastIndexAny(dbfilepath, "\\/")], 0666)
		if e != nil {
			dpr(e)
		}
	}
	b.dbmaxsize = dbmaxsize
	b.Blocksize = blocksize
	if blocksize >= led(head) {
		b.Endpos = blocksize * 2
		b.Headsize = blocksize * 2
	} else {
		b.Endpos = led(head) * 2
		b.Headsize = led(head) * 2
	}
	b.Curid = 0
	b.AttrBits = 1
	b.BlockDbCntBits = 16
	_, pse := os.Stat(dbfilepath)
	var dfe error
	b.df, dfe = os.OpenFile(dbfilepath, os.O_CREATE|os.O_RDWR, 0666)
	if dfe != nil {
		dpr(dfe)
		return nil
	}
	if runtime.GOOS == "windows" && si(dbfilepath, "\\\\.\\") == -1 || runtime.GOOS != "windows" && si(dbfilepath, "/dev/") == -1 {
		ed, ede := b.df.Seek(0, os.SEEK_END)
		if ede != nil {
			wpr("block open error", ede)
			return nil
		}
		if ed < dbmaxsize {
			b.df.Truncate(dbmaxsize)
			b.df.Sync()
		}
	}
	if pse != nil {
		b.WriteHead(head)
	} else {
		b.ReadHead(head)
	}
	b.BlockDbsizeBits = nbin[int64](b.Blocksize - 1)
	b.AddrBits = nbin[int64](maxsize-1) - b.BlockDbsizeBits
	b.AttrAddrBits = b.AttrBits + b.AddrBits                               //链块头部:AttrBits(1bit是否有下一块+1bit是否有块数量)+38bit地址左移bocksize位数+[32bits连续块数量]+数据
	b.AttrAddrBknBtn = dDivCeil(b.AttrBits+b.AddrBits+b.BlockDbCntBits, 8) //
	b.TwoAddrBtn = dDivCeil(b.AddrBits*2, 8)                               //用于前后移动的数据块,例如数据池;
	//参数完毕,初始化对象
	b.freepool = b.NewFixSizePool(dDivCeil(b.AddrBits+1, 8), b.FreeCurAddr, b.FreeBufPos)
	return b
}

func (b *BlockDb) NewId() (nid int64) {
	return atomic.AddInt64(&b.Curid, 1)
}

// head bufferz中无自定义数据可以为nil;
func (b *BlockDb) Sync(hb []byte) (er error) {
	b.freepool.Sync()
	er = b.WriteHead(hb)
	return er
}

// =Sync;head block after 109 bytes is user self space; last 20 bytes is sha1;hb size align sector;
func (b *BlockDb) WriteHead(hb []byte) error {
	if led(hb)%b.Blocksize != 0 {
		panic("block size error")
	}
	if hb == nil {
		hb = make([]byte, b.Blocksize)
	}
	b.df.Sync()
	if b.Endpos == 0 {
		b.Endpos = 2 * led(hb)
	}
	if b.freepool != nil {
		b.FreeCurAddr = b.freepool.addr
		b.FreeBufPos = b.freepool.blockbufpos
	}
	if len(BlockDbHeadMark) > 10 {
		BlockDbHeadMark = BlockDbHeadMark[:10]
	}
	copy(hb, BlockDbHeadMark)
	b.Headinnerend = 10
	zsn[int64](hb, 10*8, 18*8, b.dbmaxsize)
	b.Headinnerend += 8
	zsn[int64](hb, 18*8, 26*8, b.Blocksize)
	b.Headinnerend += 8
	zsn[int64](hb, 26*8, 34*8, b.Endpos)
	b.Headinnerend += 8
	zsn[int64](hb, 34*8, 42*8, b.Headsize)
	b.Headinnerend += 8
	zsn[int64](hb, 42*8, 50*8, b.Curid)
	b.Headinnerend += 8
	zsn[int64](hb, 50*8, 58*8, b.FreeCurAddr)
	b.Headinnerend += 8
	zsn[int64](hb, 58*8, 66*8, b.FreeBufPos)
	b.Headinnerend += 8
	zsn[int64](hb, 66*8, 74*8, b.AttrBits)
	b.Headinnerend += 8

	a1 := sha1.New()
	a1.Write(hb[:len(hb)-20])
	copy(hb[len(hb)-20:], a1.Sum(nil))
	b.df.Seek(i8(len(hb)), os.SEEK_SET)
	b.df.Write(hb)
	b.df.Sync()
	b.df.Seek(0, os.SEEK_SET)
	b.df.Write(hb)
	b.df.Sync()
	return nil
}

func (b *BlockDb) ReadHead(hb []byte) error {
	if led(hb)%b.Blocksize != 0 {
		panic("block size error")
	}
	if hb == nil {
		hb = make([]byte, b.Blocksize)
	}
	hb1 := make([]byte, b.Blocksize)
	b.df.ReadAt(hb, 0)
	b.df.ReadAt(hb1, led(hb))
	a := sha1.New()
	a.Write(hb[:len(hb)-20])
	a1 := sha1.New()
	a1.Write(hb1[:len(hb1)-20])
	s0 := a.Sum(nil)
	s1 := a1.Sum(nil)
	b0 := bytes.Compare(hb[len(hb)-20:], s0) == 0
	b1 := bytes.Compare(hb1[len(hb1)-20:], s1) == 0
	if b0 == true && b1 == true || b0 == true && b1 == false || b0 == false && b1 == true {
		wfirst := false
		if b0 == true && b1 == true && bytes.Compare(s0, s1) != 0 {
			copy(hb, hb1)
			wfirst = true
		} else if b0 == false && b1 == true {
			copy(hb, hb1)
			wfirst = true
		}
		b.Headinnerend = 10
		b.dbmaxsize = zgn[int64](hb, 10*8, 18*8)
		b.Headinnerend += 8
		b.Blocksize = zgn[int64](hb, 18*8, 26*8)
		b.Headinnerend += 8
		b.Endpos = zgn[int64](hb, 26*8, 34*8)
		b.Headinnerend += 8
		b.Headsize = zgn[int64](hb, 34*8, 42*8)
		b.Headinnerend += 8
		b.Curid = zgn[int64](hb, 42*8, 50*8)
		b.Headinnerend += 8
		b.FreeCurAddr = zgn[int64](hb, 50*8, 58*8)
		b.Headinnerend += 8
		b.FreeBufPos = zgn[int64](hb, 58*8, 66*8)
		b.Headinnerend += 8
		b.AttrBits = zgn[int64](hb, 66*8, 74*8)
		b.Headinnerend += 8

		if wfirst {
			b.df.WriteAt(hb, 0)
			b.df.Sync()
		}
		return nil
	} else {
		ppr("数据库开失败")
		return e("block data eror")
	}
}

func (b *BlockDb) NewBlockDbAddr(size int64) (addr int64, er error) {
	if size%b.Blocksize != 0 {
		size += b.Blocksize - size%b.Blocksize
		ppr("new space mod blocksize none zero error.")
	}
	if b.Endpos+size <= b.dbmaxsize {
		addr = b.Endpos
		b.Endpos += size
		return addr, nil
	} else {
		if runtime.GOOS == "windows" && si(b.path, "\\\\.\\") == -1 || runtime.GOOS != "windows" && si(b.path, "/dev/") == -1 {
			olddbsize := b.dbmaxsize
			er := b.df.Truncate(olddbsize + size)
			if er != nil {
				return 0, er
			}
			b.dbmaxsize += size
			er = b.df.Sync()
			if er != nil {
				return 0, er
			}
			return olddbsize, nil
		}
		return 0, e("分配空间超出数据库大小错误")
	}
}

func (b *BlockDb) Close(hb []byte) (er error) {
	if b.df != nil {
		er = b.Sync(hb)
		if er != nil {
			return er
		}
		er = b.df.Close()
		b.df = nil
		return er
	}
	return nil
}

// 返回nil失败; 链块头部:1bit是否有下一块+1bit是否有块数量+38bit地址左移bocksize位数+[32bit连续块数量]+数据
func (b *BlockDb) Alloc(size int64) (addrs []int64, er error) {
	if size == 0 {
		size = b.Blocksize //也许是要个固定地址
		return nil, e("algorithm error")
	}
	remainsize := size
	for {
		fad := b.freepool.Get()
		if len(fad) == 0 {
			break
		}
		addr := zgn[int64](fad, 0, led(fad)*8)
		if addr&(1<<b.AddrBits) != 0 { //是两个数值的范围存储空间;
			addr &^= 1 << b.AddrBits //范围尾端地址
			fad1 := b.freepool.Get()
			addrb := zgn[int64](fad1, 0, led(fad1)*8) //范围开始地址
			if addrb&(1<<b.AddrBits) != 0 {
				return nil, e("Alloc 释放空间栈记录开始值大于结束值错误:", "begin", addrb, "end", addr)
			}
			if addrb == 0 {
				ppr("Alloc 不可能出现的开始未知错误", "size", size, "addrbegin", addrb, "addrend", addr)
			}
			if b.AttrAddrBknBtn+remainsize <= b.Blocksize {
				addrs = append(addrs, addr-b.Blocksize)
				freeblocksize := (addr - addrb) - b.Blocksize
				if freeblocksize == b.Blocksize {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])
				} else {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])                                       //Put开始地址
					b.freepool.Put(dz((addrb + freeblocksize) | (1 << b.AddrBits))[8-dDivCeil(1+b.AddrBits, 8):]) //put结束地址
				}
				return addrs, nil
			} else if remainsize+b.AttrAddrBknBtn <= addr-addrb {
				remainblocksize := b.AttrAddrBknBtn + remainsize + modmiss[int64](b.AttrAddrBknBtn+remainsize, b.Blocksize)
				addrs = append(addrs, (addr-remainblocksize)|(1<<b.AddrBits))
				addrs = append(addrs, addr)
				freeblocksize := (addr - addrb) - remainblocksize
				if freeblocksize == b.Blocksize {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])
				} else {
					b.freepool.Put(dz(addrb)[8-dDivCeil(1+b.AddrBits, 8):])
					b.freepool.Put(dz((addrb + freeblocksize) | (1 << b.AddrBits))[8-dDivCeil(1+b.AddrBits, 8):])
				}
				return addrs, nil
			} else { //地址空间不够
				for st := addrb; st < addr; st += ((1 << (b.BlockDbCntBits)) - 1) * b.Blocksize { //块数量能表示的最大中间块大小
					if st+((1<<(b.BlockDbCntBits))-1)*b.Blocksize < addr {
						addrs = append(addrs, st|(1<<b.AddrBits))
						addrs = append(addrs, st+((1<<(b.BlockDbCntBits))-1)*b.Blocksize)
						remainsize -= ((1<<(b.BlockDbCntBits))-1)*b.Blocksize - b.AttrAddrBknBtn
					} else {
						if addr-st == b.Blocksize {
							addrs = append(addrs, st)
							remainsize -= b.Blocksize - b.AttrAddrBknBtn
						} else {
							addrs = append(addrs, st|(1<<b.AddrBits))
							addrs = append(addrs, addr)
							remainsize -= addr - st - b.AttrAddrBknBtn
						}
					}
				}
			}
		} else { //1个blocksize
			addrs = append(addrs, addr)
			if b.Blocksize-b.AttrAddrBknBtn >= remainsize {
				return addrs, nil
			} else {
				remainsize -= b.Blocksize - b.AttrAddrBknBtn
			}
		}
	}
	if b.AttrAddrBknBtn+remainsize <= b.Blocksize {
		addr, er := b.NewBlockDbAddr(b.Blocksize)
		if er != nil {
			return nil, er
		}
		if addr > 0 {
			addrs = append(addrs, addr)
			return addrs, nil
		} else {
			return nil, e("分配空间失败,没有可用空间用于分配错误.")
		}
	} else { //有append不能有最大大小:if b.AttrAddrBknBtn+remainsize <= 1<<(b.AttrAddrBknBtn*8) { //小于最后一块能表示的最大大小
		for b.AttrAddrBknBtn+remainsize > (1<<(b.BlockDbCntBits))*b.Blocksize {
			addr, er := b.NewBlockDbAddr((1 << (b.BlockDbCntBits)) * b.Blocksize)
			if er != nil {
				return nil, er
			}
			if addr > 0 {
				addrs = append(addrs, addr|(1<<b.AddrBits))
				addrs = append(addrs, addr+(1<<(b.BlockDbCntBits))*b.Blocksize)
				remainsize -= (1<<(b.BlockDbCntBits))*b.Blocksize - b.AttrAddrBknBtn
			} else {
				return nil, e("分配空间失败,没有可用空间用于分配错误.")
			}
		}
		if remainsize > 0 {
			remainblocksize := b.AttrAddrBknBtn + remainsize + modmiss[int64](b.AttrAddrBknBtn+remainsize, b.Blocksize)
			addr, er := b.NewBlockDbAddr(remainblocksize)
			if er != nil {
				return nil, er
			}
			if addr > 0 {
				addrs = append(addrs, addr|(1<<b.AddrBits))
				addrs = append(addrs, addr+remainblocksize)
				return addrs, nil
			} else {
				return nil, e("分配空间失败,没有可用空间用于分配错误.")
			}
		} else {
			return addrs, nil
		}
	}
}

func (b *BlockDb) Free(addrb, addre int64) (er error) {
	if addre < addrb {
		ppr("结尾地址大于开始地址错误")
	}
	if addrb == 0 {
		ppr("address value is 0 error")
	}
	if addrb-addre == 0 {
		return nil
	}
	if addrb%b.Blocksize != 0 && addre%b.Blocksize != 0 {
		ppr("地址没有块对齐", "addr begin", addrb, "addr end", addre, "addre%b.Blocksize", addre%b.Blocksize)
		return e("地址没有块对齐", "addr begin", addrb, "addr end", addre, "addre%b.Blocksize", addre%b.Blocksize)
	}
	if addre-addrb == b.Blocksize {
		// if addrb >= 1<<b.AddrBits {
		// 	ppr("address value error")
		// }
		er = b.freepool.Put(dz(addrb)[8-dDivCeil(b.AddrBits+1, 8):])
	} else {
		addrb &^= 1 << b.AddrBits //释放地址段开始位置清理标记
		b.freepool.Put(dz(addrb)[8-dDivCeil(b.AddrBits+1, 8):])
		er = b.freepool.Put(dz(addre | (1 << b.AddrBits))[8-dDivCeil(b.AddrBits+1, 8):])
	}
	return er
}

func (b *BlockDb) FreeAll(addrs []int64) (er error) {
	sort.Slice(addrs, func(i, j int) bool {
		return addrs[i]&^(1<<b.AddrBits) < addrs[j]&^(1<<b.AddrBits)
	})
	for i := 0; i < len(addrs); i += 1 {
		if addrs[i]&(1<<b.AddrBits) != 0 {
			beg := addrs[i] &^ (1 << b.AddrBits)
			end := addrs[i+1]
			i += 1
			for i+1 < len(addrs) && end == addrs[i+1]&^(1<<b.AddrBits) {
				if addrs[i+1]&(1<<b.AddrBits) != 0 {
					end = addrs[i+2]
					i += 2
				} else {
					end = addrs[i+1] + b.Blocksize
					i += 1
				}
			}
			er = b.Free(beg, end)
		} else {
			beg := addrs[i]
			end := addrs[i] + b.Blocksize
			for i+1 < len(addrs) && end == addrs[i+1]&^(1<<b.AddrBits) {
				if addrs[i+1]&(1<<b.AddrBits) != 0 {
					end = addrs[i+2]
					i += 2
				} else {
					end = addrs[i+1] + b.Blocksize
					i += 1
				}
			}
			er = b.Free(beg, end)
		}
		if er != nil {
			return er
		}
	}
	return nil
}

func (b *BlockDb) PeekAddr() (addr int64) {
	fad := b.freepool.Get()
	if len(fad) == 0 {
		return b.Endpos
	}
	addr = zgn[int64](fad, 0, led(fad)*8)
	if addr&(1<<b.AddrBits) != 0 {
		addr &^= 1 << b.AddrBits
		return addr
	} else {
		return addr
	}
}

// 返回0失败;地址:2bit attr+addr bits+16 bits block count;
func (b *BlockDb) WriteAll(data []byte) (newaddr int64, er error) {
	addrs, er := b.Alloc(led(data))
	if er != nil {
		return 0, er
	}
	blockbuf := make([]byte, b.Blocksize)
	dcur := i8(0)
	for i := 0; i < len(addrs); i += 1 {
		addr := addrs[i]
		if addr&(1<<b.AddrBits) != 0 {
			blockcnt := (addrs[i+1] - (addr &^ (1 << b.AddrBits))) / b.Blocksize
			if i+1 == len(addrs)-1 { //最后1块记录这块大小块数量;
				zsn[int64](blockbuf, 0, b.AttrBits, 0)                                  //0 表示最后一块, 1 表示有下一块;
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, led(data)-dcur) //有下一块时, 这里是地址, 最后一块这里是最后一块数据大小;
				zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, blockcnt-1)    //块的数量最后块填0表示无效;
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:dcur+b.Blocksize-b.AttrAddrBknBtn])
				b.df.WriteAt(blockbuf, addrs[i]&^(1<<b.AddrBits))
				dcur += b.Blocksize - b.AttrAddrBknBtn
				b.df.WriteAt(data[dcur:], addrs[i]&^(1<<b.AddrBits)+b.Blocksize) //没按照块写
				return addrs[0] &^ (1 << b.AddrBits), nil
			} else {
				zsn[int64](blockbuf, 0, b.AttrBits, 1)
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrs[i+2]&^(1<<b.AddrBits))
				if blockcnt > 1<<(b.BlockDbCntBits) {
					ppr("中间块数量分配错误", blockcnt)
				}
				zsn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8, blockcnt-1) //块数量存时-1
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:dcur+b.Blocksize-b.AttrAddrBknBtn])
				b.df.WriteAt(blockbuf, addrs[i]&^(1<<b.Blocksize))
				dcur += b.Blocksize - b.AttrAddrBknBtn
				b.df.WriteAt(data[dcur:dcur+(blockcnt-1)*b.Blocksize], addrs[i]&^(1<<b.Blocksize)+b.Blocksize)
				dcur += (blockcnt - 1) * b.Blocksize
			}
		} else { //单块blocksize
			if i == len(addrs)-1 {
				zsn[int64](blockbuf, 0, b.AttrBits, 0) //没下一块
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, led(data)-dcur)
				zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0) //0就是1块
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:])
				b.df.WriteAt(blockbuf, addrs[i])
				return addrs[0] &^ (1 << b.AddrBits), nil
			} else {
				zsn[int64](blockbuf, 0, b.AttrBits, 1) //有下一块
				zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrs[i+1])
				zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0) //0就是1块
				copy(blockbuf[b.AttrAddrBknBtn:], data[dcur:dcur+b.Blocksize-b.AttrAddrBknBtn])
				b.df.WriteAt(blockbuf, addrs[i])
				dcur += b.Blocksize - b.AttrAddrBknBtn
			}
		}
	}
	return 0, e("不可能的运行位置", "data len", len(data), "dcur", dcur)
}

func (b *BlockDb) ReadAll(inaddr int64, inbuf []byte) (out []byte, er error) {
	if inaddr <= 0 {
		return nil, e("数据地址不可能小于等于0")
	}
	if inbuf != nil {
		inbuf = inbuf[:0]
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	for {
		_, rder := b.df.ReadAt(blockbuf, addr)
		if rder != nil {
			return nil, rder
		}
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1 //0最后块,1表示有下一块
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8) + 1 //块数量去除时加1
		switch attr {
		case 0:
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				inbuf = append(inbuf, blockbuf[b.AttrAddrBknBtn:b.AttrAddrBknBtn+addr_or_size]...)
				return inbuf, nil
			} else {
				inbuf = append(inbuf, blockbuf[b.AttrAddrBknBtn:]...)
				addrcur := addr + b.Blocksize
				rdbuf := make([]byte, 256*1024)
				for ad := b.Blocksize - b.AttrAddrBknBtn; ad < addr_or_size; ad += 256 * 1024 {
					rdlen := i8(256 * 1024)
					if addr_or_size-ad < 256*1024 {
						rdlen = addr_or_size - ad
					}
					b.df.ReadAt(rdbuf[:rdlen], addrcur)
					inbuf = append(inbuf, rdbuf[:rdlen]...)
					addrcur += rdlen
				}
				return inbuf, nil
			}
		case 1:
			inbuf = append(inbuf, blockbuf[b.AttrAddrBknBtn:]...)
			addrcur := addr + b.Blocksize
			rdbuf := make([]byte, 256*1024)
			for ad := b.Blocksize; ad < blockcnt*b.Blocksize; ad += 256 * 1024 {
				rdlen := i8(256 * 1024)
				if blockcnt*b.Blocksize-ad < 256*1024 {
					rdlen = blockcnt*b.Blocksize - ad
				}
				b.df.ReadAt(rdbuf[:rdlen], addrcur)
				inbuf = append(inbuf, rdbuf[:rdlen]...)
				addrcur += rdlen
			}
			addr = addr_or_size
		default:
			return nil, e("错误属性标记")
		}
	}
	return nil, e("不可能运行到的位置", inaddr, len(inbuf))
}

func (b *BlockDb) Append(inaddr int64, appenddata []byte) (er error) {
	if inaddr <= 0 {
		return e("数据地址不可能小于等于0")
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1                               //0 最后块,1 有下一块
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)         //最后块这里是最后块数据大小,否则是下一块地址
		blockcnt := zgn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8) + 1 //块数量去除时加1
		switch attr {
		case 0:
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				if led(appenddata)+addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
					copy(blockbuf[b.AttrAddrBknBtn+addr_or_size:], appenddata)
					zsn[int64](blockbuf, 0, b.AttrBits, 0)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addr_or_size+led(appenddata))
					zsn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8, 0) //块数量存时-1
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				} else {
					copy(blockbuf[b.AttrAddrBknBtn+addr_or_size:], appenddata[:b.Blocksize-b.AttrAddrBknBtn-addr_or_size])
					addrwrite, er := b.WriteAll(appenddata[b.Blocksize-b.AttrAddrBknBtn-addr_or_size:])
					if er != nil {
						return er
					}
					zsn[int64](blockbuf, 0, b.AttrBits, 1)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrite)
					zsn[int64](blockbuf, b.AttrBits+b.AddrBits, b.AttrAddrBknBtn*8, 0) //块数量存时-1
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				}
			} else {
				if led(appenddata)+addr_or_size <= blockcnt*b.Blocksize-b.AttrAddrBknBtn {
					lastblockaddr := addr + blockcnt*b.Blocksize - b.Blocksize
					blockbuf1 := make([]byte, b.Blocksize)
					b.df.ReadAt(blockbuf1, lastblockaddr)
					lastblocksize := (b.AttrAddrBknBtn + addr_or_size) % b.Blocksize
					copy(blockbuf1[lastblocksize:], appenddata)
					b.df.WriteAt(blockbuf1, lastblockaddr)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addr_or_size+led(appenddata))
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				} else {
					lastblockaddr := addr + blockcnt*b.Blocksize - b.Blocksize
					blockbuf1 := make([]byte, b.Blocksize)
					b.df.ReadAt(blockbuf1, lastblockaddr)
					lastblocksize := (b.AttrAddrBknBtn + addr_or_size) % b.Blocksize
					copy(blockbuf1[lastblocksize:], appenddata[:b.Blocksize-lastblocksize])
					b.df.WriteAt(blockbuf1, lastblockaddr)
					addrwrote, er := b.WriteAll(appenddata[b.Blocksize-lastblocksize:])
					if er != nil {
						return er
					}
					zsn[int64](blockbuf, 0, b.AttrBits, 1)
					zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrote)
					_, er = b.df.WriteAt(blockbuf, addr)
					return er
				}
			}
		case 1:
			addr = addr_or_size
		default:
			return e("位置属性值")
		}
	}
	return e("不可能运行到的位置", inaddr, len(appenddata))
}

func (b *BlockDb) WriteAt(inaddr, pos int64, data []byte, truncate bool) (er error) {
	//这种方式不是安全的写,中途断电可能数据错误
	if inaddr <= 0 {
		return e("数据地址不可能小于等于0")
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	curpos := i8(0)
	pdata := data
	freeaddr1 := func(addr1 int64) bool {
		addrs := []int64{}
		for {
			b.df.ReadAt(blockbuf, addr1)
			attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b11
			addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
			blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8) + 1
			switch attr {
			case 0:
				if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
					addrs = append(addrs, dabs(addr1))
					b.FreeAll(addrs)
					return true
				} else {
					addrs = append(addrs, dabs(addr1)|(1<<b.AddrBits))
					addrs = append(addrs, dabs(addr1)+blockcnt*b.Blocksize)
					b.FreeAll(addrs)
					return true
				}
			case 1:
				addrs = append(addrs, dabs(addr1)|(1<<b.AddrBits))
				addrs = append(addrs, dabs(addr1)+blockcnt*b.Blocksize)
				addr1 = addr_or_size
			default:
				ppr("未知属性值")
			}
		}
		return false
	}
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b11
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8) + 1
		switch attr {
		case 0: //表示最后一块;
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				if pos <= curpos+b.Blocksize-b.AttrAddrBknBtn {
					back := curpos + b.Blocksize - b.AttrAddrBknBtn - pos
					if led(pdata) <= back {
						bufst := b.Blocksize - back
						copy(blockbuf[bufst:], pdata)
						zsn[int64](blockbuf, 0, b.AttrBits, 0)
						lsize := bufst - b.AttrAddrBknBtn + led(pdata)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, lsize)
						zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0)
						b.df.WriteAt(blockbuf, addr)
						return nil
					} else {
						start := b.Blocksize - back
						copy(blockbuf[start:], pdata[:back])
						pdata = pdata[back:]
						addrwrite, er := b.WriteAll(pdata)
						if er != nil {
							return er
						}
						zsn[int64](blockbuf, 0, b.AttrBits, 1)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrite)
						zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, 0)
						_, er = b.df.WriteAt(blockbuf, addr)
						return er
					}
				} else {
					return b.Append(inaddr, append(make([]byte, pos-(curpos+addr_or_size)), pdata...))
				}
			} else {
				if pos <= curpos+blockcnt*b.Blocksize-b.AttrAddrBknBtn {
					back := curpos + blockcnt*b.Blocksize - b.AttrAddrBknBtn - pos
					if led(pdata) <= back {
						staddr := addr + blockcnt*b.Blocksize - back
						edaddr := staddr + led(pdata)
						datasize := (blockcnt*b.Blocksize - b.AttrAddrBknBtn - back) + led(pdata)
						if staddr%b.Blocksize != 0 {
							bufed := staddr % b.Blocksize
							staddr = staddr - staddr%b.Blocksize
							if staddr == addr {
								cped := led(blockbuf[bufed:])
								if led(pdata) < cped {
									cped = led(pdata)
								}
								copy(blockbuf[bufed:], pdata[:cped])
								pdata = pdata[cped:]
							} else {
								blockbuf1 := make([]byte, b.Blocksize)
								b.df.ReadAt(blockbuf1, staddr)
								cped := led(blockbuf1[bufed:])
								if led(pdata) < cped {
									cped = led(pdata)
								}
								copy(blockbuf1[bufed:], pdata[:cped])
								pdata = pdata[cped:]
								b.df.WriteAt(blockbuf1, staddr)
							}
							staddr += b.Blocksize
						}
						if edaddr%b.Blocksize != 0 {
							bufed := edaddr % b.Blocksize
							edaddr = edaddr - edaddr%b.Blocksize
							blockbuf1 := make([]byte, b.Blocksize)
							b.df.ReadAt(blockbuf1, edaddr)
							cpst := led(pdata) - bufed
							if cpst >= 0 { //开始结束在同一块中会负数无效
								if cpst > led(pdata) {
									cpst = led(pdata)
								}
								copy(blockbuf1[:bufed], pdata[cpst:])
								if cpst < led(pdata) {
									b.df.WriteAt(blockbuf1, edaddr)
								}
							}
						}
						if edaddr-staddr > 0 && edaddr-staddr <= led(pdata) {
							b.df.WriteAt(pdata[:edaddr-staddr], staddr)
						}
						if truncate {
							zsn[int64](blockbuf, 0, b.AttrBits, 0)
							zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, datasize)
							nowblockcnt := dDivCeil(b.AttrAddrBknBtn+datasize, b.Blocksize)
							if blockcnt-nowblockcnt == 1 {
								b.FreeAll([]int64{addr + blockcnt*b.Blocksize - b.Blocksize})
							} else if blockcnt-nowblockcnt > 1 {
								b.FreeAll([]int64{(addr + blockcnt*b.Blocksize - (blockcnt-nowblockcnt)*b.Blocksize) | (1 << b.AddrBits), addr + blockcnt*b.Blocksize})
							}
							zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, nowblockcnt-1)
							b.df.WriteAt(blockbuf, addr)
							return nil
						} else {
							//不truncate,直接写回去
							return nil
						}
					} else {
						staddr := addr + blockcnt*b.Blocksize - back
						edaddr := addr + blockcnt*b.Blocksize
						if staddr%b.Blocksize != 0 {
							bufed := staddr % b.Blocksize
							staddr = staddr - staddr%b.Blocksize
							if staddr == addr {
								cped := led(blockbuf[bufed:])
								if cped > led(pdata) {
									cped = led(pdata)
								}
								copy(blockbuf[bufed:], pdata[:cped])
								pdata = pdata[cped:]
							} else {
								blockbuf1 := make([]byte, b.Blocksize)
								b.df.ReadAt(blockbuf1, staddr)
								cped := led(blockbuf1[bufed:])
								if cped > led(pdata) {
									cped = led(pdata)
								}
								copy(blockbuf1[bufed:], pdata[:cped])
								pdata = pdata[cped:]
								b.df.WriteAt(blockbuf1, staddr)
							}
							staddr += b.Blocksize
						}
						b.df.WriteAt(pdata[:edaddr-staddr], staddr)
						pdata = pdata[edaddr-staddr:]
						addrwrote, er := b.WriteAll(pdata)
						if er != nil {
							return er
						}
						zsn[int64](blockbuf, 0, b.AttrBits, 1)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, addrwrote)
						_, er = b.df.WriteAt(blockbuf, addr)
						return er
					}
				} else {
					return b.Append(inaddr, append(make([]byte, pos-(curpos+addr_or_size)), pdata...))
				}
			}
		case 1:
			if pos < curpos+blockcnt*b.Blocksize-b.AttrAddrBknBtn {
				back := curpos + blockcnt*b.Blocksize - b.AttrAddrBknBtn - pos
				if led(pdata) <= back {
					staddr := addr + blockcnt*b.Blocksize - back
					edaddr := addr + blockcnt*b.Blocksize - back + led(pdata)
					dsize := edaddr - (addr + b.AttrAddrBknBtn)
					if staddr%b.Blocksize != 0 || staddr == addr {
						bufed := staddr % b.Blocksize
						staddr = staddr - staddr%b.Blocksize
						if staddr == addr {
							cped := led(blockbuf[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf, addr)
						} else {
							b.df.ReadAt(blockbuf, staddr)
							cped := led(blockbuf[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf, staddr)
						}
						staddr += b.Blocksize
					}
					if edaddr%b.Blocksize != 0 {
						bufed := edaddr % b.Blocksize
						edaddr = edaddr - edaddr%b.Blocksize
						blockbuf1 := make([]byte, b.Blocksize)
						b.df.ReadAt(blockbuf1, edaddr)
						cpst := led(pdata) - bufed
						if cpst >= 0 { //开始结束在同一块中会负数无效
							if cpst > led(pdata) {
								cpst = led(pdata)
							}
							copy(blockbuf1[:bufed], pdata[cpst:])
							if cpst < led(pdata) {
								b.df.WriteAt(blockbuf1, edaddr)
							}
						}
					}
					if edaddr-staddr >= 0 && edaddr-staddr <= led(pdata) {
						b.df.WriteAt(pdata[:edaddr-staddr], staddr)
					}
					if truncate {
						freeaddr1(addr_or_size)
						zsn[int64](blockbuf, 0, b.AttrBits, 0)
						zsn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits, dsize)
						nowblockcnt := dDivCeil(b.AttrAddrBknBtn+dsize, b.Blocksize)
						if blockcnt-nowblockcnt == 1 {
							b.FreeAll([]int64{addr + blockcnt*b.Blocksize - b.Blocksize})
						} else if blockcnt-nowblockcnt > 1 {
							b.FreeAll([]int64{(addr + blockcnt*b.Blocksize - (blockcnt-nowblockcnt)*b.Blocksize) | (1 << b.AddrBits), addr + blockcnt*b.Blocksize})
						}
						zsn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8, nowblockcnt-1)
						b.df.WriteAt(blockbuf, addr)
						return nil
					} else {
						//不truncate,直接写回去
						return nil
					}
				} else {
					staddr := addr + blockcnt*b.Blocksize - back
					edaddr := addr + blockcnt*b.Blocksize
					if staddr%b.Blocksize != 0 {
						bufed := staddr % b.Blocksize
						staddr = staddr - staddr%b.Blocksize
						if staddr == addr {
							cped := led(blockbuf[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf, addr)
						} else {
							blockbuf1 := make([]byte, b.Blocksize)
							b.df.ReadAt(blockbuf1, staddr)
							cped := led(blockbuf1[bufed:])
							if cped > led(pdata) {
								cped = led(pdata)
							}
							copy(blockbuf1[bufed:], pdata[:cped])
							pdata = pdata[cped:]
							b.df.WriteAt(blockbuf1, staddr)
						}
						staddr += b.Blocksize
					}
					b.df.WriteAt(pdata[:edaddr-staddr], staddr)
					pdata = pdata[edaddr-staddr:]
				}
			}
			curpos += blockcnt*b.Blocksize - b.AttrAddrBknBtn
			addr = addr_or_size
		default:
			ppr("位置链块头部标记")
		}
	}
	ppr("不可能运行到的位置", inaddr, len(data))
	return nil
}

// data多大读取多少
func (b *BlockDb) ReadAt(inaddr, pos int64, data []byte) (outdata []byte, er error) {
	//这种方式不是安全的写,中途断电可能数据错误
	if inaddr <= 0 {
		return nil, e("数据地址不可能小于等于0")
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	curpos := i8(0)
	pdata := data
	buf := make([]byte, 256*1024)
	blockbuf1 := make([]byte, b.Blocksize)
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8) + 1
		switch attr {
		case 0: //表示最后一块;
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				if pos <= curpos+addr_or_size {
					i := i8(0)
					for ; i < led(pdata) && b.AttrAddrBknBtn+i < b.AttrAddrBknBtn+addr_or_size; i += 1 {
						pdata[i] = blockbuf[b.AttrAddrBknBtn+i]
					}
					pdata = pdata[i:]
					return data[:len(data)-len(pdata)], nil
				} else {
					return data[:0], nil
				}
			} else {
				blockcnt := dDivCeil(addr_or_size, b.Blocksize)
				if pos <= curpos+addr_or_size {
					back := curpos + blockcnt*b.Blocksize - pos
					staddr := addr + blockcnt*b.Blocksize - back
					var edaddr int64
					if led(pdata) <= back {
						edaddr = addr + blockcnt*b.Blocksize - back + led(pdata)
					} else {
						edaddr = addr + addr_or_size
					}
					if staddr%b.Blocksize != 0 {
						bufed := staddr % b.Blocksize
						staddr = staddr - staddr%b.Blocksize
						if staddr == addr {
							i := i8(0)
							for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
								pdata[i] = blockbuf[bufed+i]
							}
							pdata = pdata[i:]
						} else {
							b.df.ReadAt(blockbuf1, staddr)
							i := i8(0)
							for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
								pdata[i] = blockbuf1[bufed+i]
							}
							pdata = pdata[i:]
						}
						staddr += b.Blocksize
					}
					if edaddr%b.Blocksize != 0 && edaddr%b.Blocksize != edaddr {
						bufed := edaddr % b.Blocksize
						edaddr = edaddr - edaddr%b.Blocksize
						blockbuf1 := make([]byte, b.Blocksize)
						b.df.ReadAt(blockbuf1, edaddr)
						i := i8(0)
						for ; i < led(pdata) && b.AttrAddrBknBtn+i < bufed; i += 1 {
							pdata[i] = blockbuf1[b.AttrAddrBknBtn+i]
						}
						pdata = pdata[i:]
					}
					for st := staddr; st < edaddr; st += 256 * 1024 {
						rdlen := i8(256 * 1024)
						if edaddr-st < 256*1024 {
							rdlen = edaddr - st
						}
						b.df.ReadAt(buf[:rdlen], staddr)
						i := i8(0)
						for ; i < led(pdata) && i < rdlen; i += 1 {
							pdata[i] = buf[i]
						}
						pdata = pdata[i:]
						if len(pdata) == 0 {
							break
						}
					}
					return data[:len(data)-len(pdata)], nil
				} else {
					return data[:0], nil
				}
			}
		case 1: //表示
			if pos < curpos+blockcnt*b.Blocksize-b.AttrAddrBknBtn {
				back := curpos + blockcnt*b.Blocksize - b.AttrAddrBknBtn - pos
				staddr := addr + blockcnt*b.Blocksize - back
				var edaddr int64
				if led(pdata) <= back {
					edaddr = addr + blockcnt*b.Blocksize - back + led(pdata)
				} else {
					edaddr = addr + blockcnt*b.Blocksize
				}
				if staddr%b.Blocksize != 0 {
					bufed := staddr % b.Blocksize
					staddr = staddr - staddr%b.Blocksize
					if staddr == addr {
						i := i8(0)
						for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
							pdata[i] = blockbuf[bufed+i]
						}
						pdata = pdata[i:]
					} else {
						b.df.ReadAt(blockbuf1, staddr)
						i := i8(0)
						for ; i < led(pdata) && bufed+i < b.Blocksize; i += 1 {
							pdata[i] = blockbuf1[bufed+i]
						}
						pdata = pdata[i:]
					}
					staddr += b.Blocksize
				}
				if edaddr%b.Blocksize != 0 && edaddr%b.Blocksize != edaddr {
					bufed := edaddr % b.Blocksize
					edaddr = edaddr - edaddr%b.Blocksize
					blockbuf1 := make([]byte, b.Blocksize)
					b.df.ReadAt(blockbuf1, edaddr)
					i := i8(0)
					for ; i < led(pdata) && b.AttrAddrBknBtn+i < bufed; i += 1 {
						pdata[i] = blockbuf1[b.AttrAddrBknBtn+i]
					}
					pdata = pdata[i:]
				}
				for st := staddr; st < edaddr; st += 256 * 1024 {
					rdlen := i8(256 * 1024)
					if edaddr-st < 256*1024 {
						rdlen = edaddr - st
					}
					b.df.ReadAt(buf[:rdlen], staddr)
					i := i8(0)
					for ; i < led(pdata) && i < rdlen; i += 1 {
						pdata[i] = buf[i]
					}
					pdata = pdata[i:]
					if len(pdata) == 0 {
						break
					}
				}
				if led(pdata) <= back {
					return data[:len(data)-len(pdata)], nil
				}
			}
			curpos += blockcnt*b.Blocksize - b.AttrAddrBknBtn
			addr = addr_or_size
		default:
			ppr("位置链块头部标记")
		}
	}
	ppr("不可能运行到的位置", inaddr, len(data))
	return data[:0], nil
}

func (b *BlockDb) FreeByAddr(inaddr int64) (er error) {
	if inaddr == 0 || inaddr == i8min || inaddr == i8max {
		return er
	}
	if inaddr < 0 {
		inaddr = dabs(inaddr)
	}
	if inaddr&(1<<b.AddrBits) != 0 {
		inaddr &^= 1 << b.AddrBits
	}
	blockbuf := make([]byte, b.Blocksize)
	addr := inaddr
	addrs := []int64{}
	for {
		b.df.ReadAt(blockbuf, addr)
		attr := zgn[int64](blockbuf, 0, b.AttrBits) & 0b1
		addr_or_size := zgn[int64](blockbuf, b.AttrBits, b.AttrBits+b.AddrBits)
		blockcnt := zgn[int64](blockbuf, b.AttrAddrBits, b.AttrAddrBknBtn*8)
		switch attr {
		case 0:
			if addr_or_size <= b.Blocksize-b.AttrAddrBknBtn {
				addrs = append(addrs, dabs(addr))
				return b.FreeAll(addrs)
			} else {
				addrs = append(addrs, dabs(addr)|(1<<b.AddrBits))
				addrs = append(addrs, dabs(addr)+blockcnt*b.Blocksize)
				return b.FreeAll(addrs)
			}
		case 1:
			addrs = append(addrs, dabs(addr)|(1<<b.AddrBits))
			addrs = append(addrs, dabs(addr)+blockcnt*b.Blocksize)
			addr = addr_or_size
		default:
			ppr("未知属性值")
		}
	}
	ppr("不可能运行到的位置", inaddr)
	return e("不可能运行到的位置", inaddr)
}

// 池块链头部:前部地址+后部地址+数据;
func (b *BlockDb) NewFixSizePool(fixsize, addr, blockbufpos int64) (pb *BlockDbFixSizePool) {
	pb = &BlockDbFixSizePool{block: b, blockbuf: make([]byte, b.Blocksize), fixsize: fixsize, addr: addr, blockbufpos: b.TwoAddrBtn}
	if pb.addr > 0 {
		b.df.ReadAt(pb.blockbuf, pb.addr)
		pb.blockbufpos = blockbufpos
	}
	return pb
}

type BlockDbFixSizePool struct {
	block       *BlockDb
	addr        int64
	fixsize     int64
	blockbuf    []byte
	blockbufpos int64
}

// 会存data前fixsize;
func (pb *BlockDbFixSizePool) Put(data []byte) (ok error) {
	if led(data) != pb.fixsize {
		ppr("put 数据大小错误", len(data), "fixsize", pb.fixsize)
		return e("put 数据大小错误", len(data), "fixsize", pb.fixsize)
	}
	if pb.addr > 0 && pb.blockbufpos+led(data) <= pb.block.Blocksize {
		copy(pb.blockbuf[pb.blockbufpos:], data[:pb.fixsize])
		pb.blockbufpos += pb.fixsize
		return nil
	} else {
		nextaddr := zgn[int64](pb.blockbuf, pb.block.AddrBits, pb.block.AddrBits*2)
		if nextaddr == 0 {
			addr, er := pb.block.NewBlockDbAddr(pb.block.Blocksize)
			if er != nil {
				return er
			}
			zsn[int64](pb.blockbuf, pb.block.AddrBits, pb.block.AddrBits*2, addr)
			pb.block.df.WriteAt(pb.blockbuf, pb.addr)
			zsn[int64](pb.blockbuf, 0, pb.block.AddrBits, pb.addr)
			zsn[int64](pb.blockbuf, pb.block.AddrBits, pb.block.AddrBits*2, 0)
			pb.addr = addr
			pb.blockbufpos = pb.block.TwoAddrBtn
			copy(pb.blockbuf[pb.blockbufpos:], data[:pb.fixsize])
			pb.blockbufpos += pb.fixsize
			return nil
		} else {
			pb.block.df.WriteAt(pb.blockbuf, pb.addr)
			pb.block.df.ReadAt(pb.blockbuf, nextaddr)
			pb.addr = nextaddr
			pb.blockbufpos = pb.block.TwoAddrBtn
			copy(pb.blockbuf[pb.blockbufpos:], data[:pb.fixsize])
			pb.blockbufpos += pb.fixsize
			return nil
		}
	}
	return e("不可能运行位置错误")
}

func (pb *BlockDbFixSizePool) Get() (data []byte) {
	if pb.blockbufpos-pb.fixsize >= pb.block.TwoAddrBtn {
		data = pb.blockbuf[pb.blockbufpos-pb.fixsize : pb.blockbufpos]
		pb.blockbufpos -= pb.fixsize
		return data
	} else {
		preaddr := zgn[int64](pb.blockbuf, 0, pb.block.AddrBits)
		if preaddr != 0 {
			pb.block.df.ReadAt(pb.blockbuf, preaddr)
			pb.blockbufpos = i8((pb.block.Blocksize-pb.block.TwoAddrBtn)/pb.fixsize) * pb.fixsize
			data = pb.blockbuf[pb.blockbufpos-pb.fixsize : pb.blockbufpos]
			pb.blockbufpos -= pb.fixsize
			return data
		}
		return nil
	}
}

// buf input nil for init buf and bufpos;
func (pb *BlockDbFixSizePool) VGet(buf *[]byte, bufpos []int64) (data []byte) {
	if *buf == nil {
		*buf = make([]byte, len(pb.blockbuf))
		bufpos = make([]int64, 1)
	}
	if bufpos[0]-pb.fixsize >= pb.block.TwoAddrBtn {
		data = (*buf)[bufpos[0]-pb.fixsize : bufpos[0]]
		bufpos[0] -= pb.fixsize
		return data
	} else {
		preaddr := zgn[int64](*buf, 0, pb.block.AddrBits)
		if preaddr != 0 {
			pb.block.df.ReadAt(*buf, preaddr)
			bufpos[0] = i8((pb.block.Blocksize-pb.block.TwoAddrBtn)/pb.fixsize) * pb.fixsize
			data = (*buf)[bufpos[0]-pb.fixsize : bufpos[0]]
			bufpos[0] -= pb.fixsize
			return data
		}
		return nil
	}
}

func (pb *BlockDbFixSizePool) Sync() (er error) {
	_, er = pb.block.df.WriteAt(pb.blockbuf, pb.addr)
	return er
}

func UserAgentRand() string {
	var useragent string
	if rand.Intn(2) == 0 {
		useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/" + Is(rand.Intn(537)) + "." + Is(rand.Intn(500)) + " (KHTML, like Gecko) Chrome/" + Is(rand.Intn(100)) + ".0." + Is(rand.Intn(4896)) + "." + Is(rand.Intn(500)) + " Safari/" + Is(rand.Intn(537)) + "." + Is(rand.Intn(36)) + " Edg/" + Is(rand.Intn(100)) + ".0." + Is(rand.Intn(1185)) + "." + Is(rand.Intn(500)) + ""
	} else {
		useragent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:" + Is(49+rand.Intn(87)) + ".0) Gecko/20100101 Firefox/" + Is(49+rand.Intn(87)) + "." + Is(rand.Intn(500)) + ""
	}
	ipr("useragent", useragent)
	return useragent //"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:136.0) Gecko/20100101 Firefox/136.0"
}

func FileSha1(filepath string) (sh1str string) {
	ff, ffe := os.OpenFile(filepath, os.O_RDONLY, 0666)
	if ffe == nil {
		npos, npose := ff.Seek(0, os.SEEK_END)
		if npose == nil {
			ff.Seek(0, os.SEEK_SET)
			buf := make([]byte, 102400)
			sh1 := sha1.New()
			for i := int64(0); i < npos; i += 102400 {
				n, ne := ff.Read(buf)
				if ne != nil {
					break
				}
				sh1.Write(buf[:n])
			}
			sh1str = fmt.Sprintf("%x", sh1.Sum(nil))
		}
		ff.Close()
	}
	return sh1str
}

func DirSha1(srcdir string, filesha1m map[string]string) error {
	srcdir = distd(srcdir)
	return dirSha1Inner(srcdir, srcdir, filesha1m)
}
func dirSha1Inner(srcroot, srccurdir string, filesha1m map[string]string) error {
	srcsubs, _ := os.ReadDir(srccurdir)
	if len(srcsubs) > 0 {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			if subfi.IsDir() {
				dirSha1Inner(srcroot, srccurdir+subfi.Name()+"/", filesha1m)
			} else {
				srcfp := srccurdir + subfi.Name()
				//subfp := srcfp[len(srcroot):]
				sa1 := FileSha1(srcfp)
				filesha1m[srcfp] = sa1
			}
		}
	}
	return nil
}

func DirCmp(dir1, dir2 string) (notin2, notin1, cttnotsame []string) {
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
	notin2 = []string{}
	for k, _ := range sha1m1 {
		_, be := sha1m2[k]
		if be == false {
			notin2 = append(notin2, k)
		}
	}
	sort.Strings(notin2)
	//2在1中没有
	notin1 = []string{}
	for k, _ := range sha1m2 {
		_, be := sha1m1[k]
		if be == false {
			notin1 = append(notin1, k)
		}
	}
	sort.Strings(notin1)
	//内容不一样
	cttnotsame = []string{}
	for k, v := range sha1m2 {
		v1, be := sha1m1[k]
		if be && v != v1 {
			cttnotsame = append(cttnotsame, k)
		}
	}
	sort.Strings(cttnotsame)
	return notin2, notin1, cttnotsame
}

func DirCmpOutFull(dir1, dir2 string) (notin2, notin1, cttnotsame []string) {
	dir1 = distd(dir1)
	dir2 = distd(dir2)
	sha1m1 := make(map[string]string)
	sha1m2 := make(map[string]string)
	DirSha1(dir1, sha1m1)
	DirSha1(dir2, sha1m2)
	//移除一样的
	samekeys := []string{}
	for k, v := range sha1m1 {
		if v == sha1m2[dir2+k[len(dir1):]] {
			samekeys = append(samekeys, k)
			delete(sha1m2, dir2+k[len(dir1):])
		}
	}
	for _, key := range samekeys {
		delete(sha1m1, key)
	}
	//1在2中没有
	notin2 = []string{}
	for k, _ := range sha1m1 {
		_, be := sha1m2[dir2+k[len(dir1):]]
		if be == false {
			notin2 = append(notin2, k)
		}
	}
	sort.Strings(notin2)
	//2在1中没有
	notin1 = []string{}
	for k, _ := range sha1m2 {
		_, be := sha1m1[dir1+k[len(dir2):]]
		if be == false {
			notin1 = append(notin1, k)
		}
	}
	sort.Strings(notin1)
	//内容不一样
	cttnotsame = []string{}
	for k, v := range sha1m2 {
		v1, be := sha1m1[dir1+k[len(dir2):]]
		if be && v != v1 {
			cttnotsame = append(cttnotsame, k+"\t"+dir1+k[len(dir2):])
		}
	}
	sort.Strings(cttnotsame)
	return notin2, notin1, cttnotsame
}

func DirCmpOutFullFile(dir1, dir2, savepath string) (notin2, notin1, cttnotsame []string) {
	notin2, notin1, cttnotsame = DirCmpOutFull(dir1, dir2)
	result := "1在2中没有:\n" + strings.Join(notin2, "\n") + "\n"
	result += "2在1中没有:\n" + strings.Join(notin1, "\n") + "\n"
	result += "内容不一样:\n" + strings.Join(cttnotsame, "\n") + "\n"
	ff, _ := os.OpenFile(savepath, os.O_CREATE|os.O_TRUNC, 0666)
	ff.Write(U1(result))
	ff.Close()
	return notin2, notin1, cttnotsame
}

func FileIndentLinesTrimLineUnique(file1 string) (lines []string) {
	return BytesIndentLinesTrimLineUnique(fir(file1))
}
func BytesIndentLinesTrimLineUnique(strlines1 []byte) (lines []string) {
	return StringsIndentLinesTrimLineUnique(ssp(s(strlines1), "\n"))
}
func StringsIndentLinesTrimLineUnique(lines1 []string) (lines []string) {
	lines1m := make(map[string]bool)
	for _, li := range lines1 {
		_, be := lines1m[strs(li)]
		if be == false {
			lines1m[strs(li)] = true
			lines = append(lines, li)
		}
	}
	return lines
}

func FileLinesStatItemCount(file1 string) (itemcntm map[string]int) {
	return BytesLinesStatItemCount(fir(file1))
}
func BytesLinesStatItemCount(strlines1 []byte) (itemcntm map[string]int) {
	return StringLinesStatItemCount(s(strlines1))
}
func StringLinesStatItemCount(strlines1 string) (itemcntm map[string]int) {
	lines1 := ssp(strlines1, "\n")
	return StringsStatItemCount(lines1)
}
func StringsStatItemCount(lines1 []string) (itemcntm map[string]int) {
	for _, li := range lines1 {
		_, be := itemcntm[li]
		if be {
			itemcntm[li] += 1
		} else {
			itemcntm[li] = 1
		}
	}
	return itemcntm
}

func FileLinesUnique(file1 string) (items []string) {
	return BytesLinesUnique(fir(file1))
}
func BytesLinesUnique(strlines1 []byte) (items []string) {
	return StringLinesUnique(s(strlines1))
}
func StringLinesUnique(strlines1 string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsUnique(lines1)
}
func StringsUnique(lines1 []string) (items []string) {
	lines1m := make(map[string]bool)
	for _, li := range lines1 {
		_, be := lines1m[li]
		if be == false {
			lines1m[li] = true
			items = append(items, li)
		}
	}
	return items
}

func FileLinesSortUnique(file1 string) (items []string) {
	return BytesLinesSortUnique(fir(file1))
}
func BytesLinesSortUnique(strlines1 []byte) (items []string) {
	return StringLinesSortUnique(s(strlines1))
}
func StringLinesSortUnique(strlines1 string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsSortUnique(lines1)
}
func StringsSortUnique(lines1 []string) (items []string) {
	sort.Strings(lines1)
	pre := ""
	for _, li := range lines1 {
		if pre != li {
			pre = li
			items = append(items, li)
		}
	}
	return items
}

func FileLinesRegexMatchDeleteUnique(file1, regex string) (items []string) {
	return BytesLinesRegexMatchDeleteUnique(fir(file1), regex)
}
func BytesLinesRegexMatchDeleteUnique(strlines1 []byte, regex string) (items []string) {
	return StringLinesRegexMatchDeleteUnique(s(strlines1), regex)
}
func StringLinesRegexMatchDeleteUnique(strlines1 string, regex string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsRegexMatchDeleteUnique(lines1, regex)
}
func StringsRegexMatchDeleteUnique(lines1 []string, regex string) (items []string) {
	re, ree := regexp.Compile(regex)
	if ree != nil {
		wpr(ree)
		return
	}
	itemm := make(map[string]bool)
	for _, li := range lines1 {
		listr := str(li, "\r\n\t")
		if re.MatchString(listr) == false {
			if itemm[listr] == false {
				itemm[listr] = true
				items = append(items, listr)
			}
		}
	}
	return items
}

func FileLinesRegexMatchReserveUnique(file1, regex string) (items []string) {
	return BytesLinesRegexMatchReserveUnique(fir(file1), regex)
}
func BytesLinesRegexMatchReserveUnique(strlines1 []byte, regex string) (items []string) {
	return StringLinesRegexMatchReserveUnique(s(strlines1), regex)
}
func StringLinesRegexMatchReserveUnique(strlines1 string, regex string) (items []string) {
	lines1 := ssp(strlines1, "\n")
	return StringsRegexMatchReserveUnique(lines1, regex)
}
func StringsRegexMatchReserveUnique(lines1 []string, regex string) (items []string) {
	re, ree := regexp.Compile(regex)
	if ree != nil {
		wpr(ree)
		return
	}
	itemm := make(map[string]bool)
	for _, li := range lines1 {
		listr := str(li, "\r\n\t")
		if re.MatchString(listr) {
			if itemm[listr] == false {
				items = append(items, listr)
				itemm[listr] = true
			}
		}
	}
	return items
}

func FileLinesCompare(file1, file2 string) (notin2, notin1, sames []string) {
	return BytesLinesCompare(fir(file1), fir(file2))
}
func BytesLinesCompare(strlines1, strlines2 []byte) (notin2, notin1, sames []string) {
	return StringLinesCompare(s(strlines1), s(strlines2))
}
func StringLinesCompare(strlines1, strlines2 string) (notin2, notin1, sames []string) {
	lines1 := ssp(strlines1, "\n")
	lines2 := ssp(strlines2, "\n")
	return StringsCompare(lines1, lines2)
}
func StringsCompare(lines1, lines2 []string) (notin2, notin1, sames []string) {
	lines1m := make(map[string]bool)
	for _, li := range lines1 {
		li = strs(li)
		lines1m[li] = true
	}
	lines2m := make(map[string]bool)
	for _, li := range lines2 {
		li = strs(li)
		lines2m[li] = true
	}
	for li, _ := range lines1m {
		_, be := lines2m[li]
		if be == true {
			sames = append(sames, li)
		}
	}
	for li, _ := range lines1m {
		_, be := lines2m[li]
		if be == false {
			notin2 = append(notin2, li)
		}
	}
	for li, _ := range lines2m {
		_, be := lines1m[li]
		if be == false {
			notin1 = append(notin1, li)
		}
	}
	sort.Strings(notin2)
	sort.Strings(notin1)
	sort.Strings(sames)
	return notin2, notin1, sames
}

func FileLinesRemoveRepeat(filepath string) (uniquelines []string) {
	ctt := fir(filepath)
	return StringLinesRemoveRepeat(s(ctt))
}
func StringLinesRemoveRepeat(lines string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRemoveRepeat(lis)
}
func StringsRemoveRepeat(lis []string) (uniquelines []string) {
	linem := make(map[string]bool)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			linem[li] = true
		}
	}
	for k, _ := range linem {
		uniquelines = append(uniquelines, k)
	}
	sort.Strings(uniquelines)
	return uniquelines
}

func FileLinesRemoveRepeatSort(filepath string) (sotedlines []string) {
	ctt := fir(filepath)
	return StringLinesRemoveRepeatSor(s(ctt))
}
func StringLinesRemoveRepeatSor(lines string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRemoveRepeatSor(lis)
}
func StringsRemoveRepeatSor(lis []string) (uniquelines []string) {
	for _, k := range lis {
		uniquelines = append(uniquelines, k)
	}
	sort.Strings(uniquelines)
	return uniquelines
}

func FileLinesRegexFilter(filepath, regex string) (filteredlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexFilter(s(ctt), regex)
}
func StringLinesRegexFilter(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexFilter(lis, regex)
}
func StringsRegexFilter(lis []string, regex string) (filteredlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if re.MatchString(li) {
				filteredlines = append(filteredlines, li)
			}
		}
	}
	return filteredlines
}

func FileLinesRegexFilterSort(filepath, regex string) (filteredlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexFilterSor(s(ctt), regex)
}
func StringLinesRegexFilterSor(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexFilterSor(lis, regex)
}
func StringsRegexFilterSor(lis []string, regex string) (filteredlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if re.MatchString(li) {
				filteredlines = append(filteredlines, li)
			}
		}
	}
	sort.Strings(filteredlines)
	return filteredlines
}

func FileLinesRegexRemove(filepath, regex string) (afterremovedlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexRemove(s(ctt), regex)
}
func StringLinesRegexRemove(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexRemove(lis, regex)
}
func StringsRegexRemove(lis []string, regex string) (afterremovedlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if !re.MatchString(li) {
				afterremovedlines = append(afterremovedlines, li)
			}
		}
	}
	return afterremovedlines
}

func FileLinesRegexReplace(regex, regexRepExp, filepath string) (rlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexReplace(regex, regexRepExp, s(ctt))
}
func StringLinesRegexReplace(regex, regexRepExp, lines string) (rlines []string) {
	lis := ssp(lines, "\n")
	return StringsLinesRegexRemove(regex, regexRepExp, lis)
}
func StringsLinesRegexRemove(regex, regexRepExp string, lis []string) (rlines []string) {
	for _, li := range lis {
		li = srex(li, regex, regexRepExp, -1)
		if len(li) > 0 {
			rlines = append(rlines, li)
		}
	}
	return rlines
}

func FileLinesRegexRemoveSort(filepath, regex string) (afterremovedlines []string) {
	ctt := fir(filepath)
	return StringLinesRegexRemoveSor(s(ctt), regex)
}
func StringLinesRegexRemoveSor(lines, regex string) (uniquelines []string) {
	lis := ssp(lines, "\n")
	return StringsRegexFilterSor(lis, regex)
}
func StringsRegexRemoveSor(lis []string, regex string) (afterremovedlines []string) {
	re := regexp.MustCompile(regex)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			if !re.MatchString(li) {
				afterremovedlines = append(afterremovedlines, li)
			}
		}
	}
	sort.Strings(afterremovedlines)
	return afterremovedlines
}

func FileTableSortColumnGuessSep(filepath string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableSorColumnGuessSep(s(ctt), col)
}
func StringTableSorColumnGuessSep(stringtable string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableSorColumn(lis, sep, col)
}
func FileTableSortColumn(filepath, sep string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableSorColumn(s(ctt), sep, col)
}
func StringTableSorColumn(stringtable, sep string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableSorColumn(lis, sep, col)
}
func StringsTableSorColumn(lis []string, sep string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableSorColumn(strtable, col)
}
func StrsTableSorColumn(strtable [][]string, col int) (table [][]string) {
	return StrTableSor(strtable, col)
}

// sort any slice;变为非递归应该更快
func StrTableSor(v [][]string, col int) (o [][]string) {
	if len(v) < 1 {
		return o
	}
	left := 0
	right := len(v) - 1
	p := (left + right) / 2
	temp := v[p]
	i, j := left, right
	for i <= j {
		for j >= p && scmp(v[j][col], temp[col]) >= 0 {
			j--
		}
		if j > p {
			v[p] = v[j]
			p = j
		}
		for i <= p && scmp(v[i][col], temp[col]) <= 0 {
			i++
		}
		if i < p {
			v[p] = v[i]
			p = i
		}
	}
	v[p] = temp
	if p-left > 1 {
		StrTableSor(v[left:p], col)
	}
	if right-p > 1 {
		StrTableSor(v[p+1:right+1], col)
	}
	return v
}

func FileTableRegexFilterGuessSep(filepath, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexFilterGuessSep(s(ctt), regex, col)
}
func StringTableRegexFilterGuessSep(stringtable, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableRegexFilter(lis, sep, regex, col)
}
func FileTableRegexFilter(filepath, sep, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexFilter(s(ctt), sep, regex, col)
}
func StringTableRegexFilter(stringtable, sep, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableRegexFilter(lis, sep, regex, col)
}
func StringsTableRegexFilter(lis []string, sep, regex string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableRegexFilter(strtable, regex, col)
}
func StrsTableRegexFilter(strtable [][]string, regex string, col int) (table [][]string) {
	re := regexp.MustCompile(regex)
	for _, row := range strtable {
		if re.MatchString(row[col]) {
			table = append(table, row)
		}
	}
	return table
}

func FileTableRegexRemoveGuessSep(filepath, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexRemoveGuessSep(s(ctt), regex, col)
}
func StringTableRegexRemoveGuessSep(stringtable, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableRegexRemove(lis, sep, regex, col)
}
func FileTableRegexRemove(filepath, sep, regex string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableRegexRemove(s(ctt), sep, regex, col)
}
func StringTableRegexRemove(stringtable, sep, regex string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableRegexRemove(lis, sep, regex, col)
}
func StringsTableRegexRemove(lis []string, sep, regex string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableRegexRemove(strtable, regex, col)
}
func StrsTableRegexRemove(strtable [][]string, regex string, col int) (table [][]string) {
	re := regexp.MustCompile(regex)
	for _, row := range strtable {
		if !re.MatchString(row[col]) {
			table = append(table, row)
		}
	}
	return table
}

func FileTableDeleteColumnGuessSep(filepath string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableDeleteColumnGuessSep(s(ctt), col)
}
func StringTableDeleteColumnGuessSep(stringtable string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableDeleteColumn(lis, sep, col)
}
func FileTableDeleteColumn(filepath, sep string, col int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableDeleteColumn(s(ctt), sep, col)
}
func StringTableDeleteColumn(stringtable, sep string, col int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableDeleteColumn(lis, sep, col)
}
func StringsTableDeleteColumn(lis []string, sep string, col int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableDeleteColumn(strtable, col)
}
func StrsTableDeleteColumn(strtable [][]string, col int) (table [][]string) {
	for _, row := range strtable {
		var newrow []string
		for i := 0; i < len(row); i += 1 {
			if i != col {
				newrow = append(newrow, row[i])
			}
		}
		table = append(table, newrow)
	}
	return table
}

func FileTableExchangeColumnGuessSep(filepath string, colfrom, colto int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableExchangeColumnGuessSep(s(ctt), colfrom, colto)
}
func StringTableExchangeColumnGuessSep(stringtable string, colfrom, colto int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	commacnt := 0
	tabcnt := 0
	for _, li := range lis {
		if si(li, "\t") != -1 {
			tabcnt += 1
		}
		if si(li, ",") != -1 {
			commacnt += 1
		}
	}
	var sep string
	if commacnt > tabcnt {
		sep = ","
	} else {
		sep = "\t"
	}
	return StringsTableExchangeColumn(lis, sep, colfrom, colto)
}
func FileTableExchangeColumn(filepath, sep string, colfrom, colto int) (table [][]string) {
	ctt := fir(filepath)
	return StringTableExchangeColumn(s(ctt), sep, colfrom, colto)
}
func StringTableExchangeColumn(stringtable, sep string, colfrom, colto int) (uniquelines [][]string) {
	lis := ssp(stringtable, "\n")
	return StringsTableExchangeColumn(lis, sep, colfrom, colto)
}
func StringsTableExchangeColumn(lis []string, sep string, colfrom, colto int) (uniquelines [][]string) {
	var strtable [][]string
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			row := ssp(li, sep)
			strtable = append(strtable, row)
		}
	}
	return StrsTableExchangeColumn(strtable, colfrom, colto)
}
func StrsTableExchangeColumn(strtable [][]string, colfrom, colto int) (table [][]string) {
	for _, row := range strtable {
		var from string = row[colfrom]
		var newrow []string
		for i := 0; i < len(row); i += 1 {
			if i == colfrom {

			} else if i == colto {
				newrow = append(newrow, from)
				newrow = append(newrow, row[i])
			} else {
				newrow = append(newrow, row[i])
			}
		}
		table = append(table, newrow)
	}
	return table
}

func StringsSave(sslice []string, savepath string) error {
	return fiw(savepath, strings.Join(sslice, "\n"))
}

func StringTableSave(stable [][]string, sep, savepath string) error {
	ff, ffe := os.OpenFile(savepath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if ffe != nil {
		return ffe
	}
	defer ff.Close()
	for _, row := range stable {
		ff.Write(U1(strings.Join(row, sep) + "\n"))
	}
	return ffe
}

// tab sep key value
func FileKeyValFindNoVal(filepath string) (novalkeys []string) {
	ctt := fir(filepath)
	return StringKeyValFindNoVal(s(ctt))
}
func StringKeyValFindNoVal(ctt string) (novalkeys []string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValFindNoVal(lis)
}
func StringsKeyValFindNoVal(lis []string) (novalkeys []string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	novalkeysm := make(map[string]bool)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti == -1 {
				_, be := kvm[li]
				if be == false {
					novalkeysm[li] = false
				}
			}
		}
	}
	for key, _ := range novalkeysm {
		novalkeys = append(novalkeys, key)
	}
	sort.Strings(novalkeys)
	return novalkeys
}

// tab sep key value
func FileKeyValAllValUnique(filepath string) (novalkeys []string) {
	ctt := fir(filepath)
	return StringKeyValAllValUnique(s(ctt))
}
func StringKeyValAllValUnique(ctt string) (novalkeys []string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValAllValUnique(lis)
}
func StringsKeyValAllValUnique(lis []string) (valunique []string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	allvalm := make(map[string]bool)
	for _, val := range kvm {
		val = strs(val)
		if val != "" {
			allvalm[val] = true
		}
	}
	for key, _ := range allvalm {
		valunique = append(valunique, key)
	}
	sort.Strings(valunique)
	return valunique
}

// tab sep key value
func FileKeyValAllKeyVal(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValAllKeyVal(s(ctt))
}
func StringKeyValAllKeyVal(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValAllKeyVal(lis)
}
func StringsKeyValAllKeyVal(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	for key, val := range kvm {
		allkeyval = append(allkeyval, []string{key, val})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

// tab sep key value
func FileKeyValReverseKeyValueSamePre(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValReverseKeyValueSamePre(s(ctt))
}
func StringKeyValReverseKeyValueSamePre(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValReverseKeyValueSamePre(lis)
}
func StringsKeyValReverseKeyValueSamePre(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	vkm := make(map[string][]string)
	for key, val := range kvm {
		_, be := vkm[val]
		if be {
			vkm[val] = append(vkm[val], key)
		} else {
			vkm[val] = []string{key}
		}
	}
	for key, val := range vkm {
		samecnt := StringsSameCnt(val...)
		pkg := strr(val[0][:samecnt], "a-zA-Z0-9_-")
		allkeyval = append(allkeyval, []string{key, pkg})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

// tab sep key value
func FileKeyValKeySamePre(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValKeySamePre(s(ctt))
}
func StringKeyValKeySamePre(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValKeySamePre(lis)
}
func StringsKeyValKeySamePre(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	vkm := make(map[string][]string)
	for key, val := range kvm {
		_, be := vkm[val]
		if be {
			vkm[val] = append(vkm[val], key)
		} else {
			vkm[val] = []string{key}
		}
	}
	for key, val := range vkm {
		samecnt := StringsSameCnt(val...)
		pkg := strr(val[0][:samecnt], "a-zA-Z0-9_-")
		allkeyval = append(allkeyval, []string{pkg, key})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

// tab sep key value
func FileKeyValReverseKeyValue(filepath string) (novalkeys [][]string) {
	ctt := fir(filepath)
	return StringKeyValReverseKeyValue(s(ctt))
}
func StringKeyValReverseKeyValue(ctt string) (novalkeys [][]string) {
	lis := ssp(s(ctt), "\n")
	return StringsKeyValReverseKeyValue(lis)
}
func StringsKeyValReverseKeyValue(lis []string) (allkeyval [][]string) {
	kvm := make(map[string]string)
	for _, li := range lis {
		li = strs(li)
		if li != "" {
			ti := si(li, "\t")
			if ti != -1 {
				kvm[li[:ti]] = li[ti+1:]
			}
		}
	}
	vkm := make(map[string][]string)
	for key, val := range kvm {
		_, be := vkm[val]
		if be {
			vkm[val] = append(vkm[val], key)
		} else {
			vkm[val] = []string{key}
		}
	}
	for key, val := range vkm {
		allkeyval = append(allkeyval, []string{key, strings.Join(val, "\t")})
	}
	StrTableSor(allkeyval, 0)
	return allkeyval
}

func DirSumSha256(dir string) (string, error) {
	// First pass: collect all files
	var filenames []string
	err := filepath.WalkDir(dir, func(path string, den fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !den.IsDir() {
			filenames = append(filenames, path)
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("walk fs: %w", err)
	}

	// sort files for consistent ordering
	sort.Strings(filenames)

	// Second pass: hash file contents
	hasher := sha256.New()
	for _, filename := range filenames {
		hd, err := os.Open(filename)
		if err != nil {
			return "", fmt.Errorf("open %s: %w", filename, err)
		}

		if _, err := io.Copy(hasher, hd); err != nil {
			if err := hd.Close(); err != nil {
				return "", fmt.Errorf("close: %s: %w", filename, err)
			}
			return "", fmt.Errorf("hash %s: %w", filename, err)
		}

		if err := hd.Close(); err != nil {
			return "", fmt.Errorf("close %s: %w", filename, err)
		}
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

var EnPunctNoDotForRegex string = "~`!@#$%\\^&*\\(\\)_\\+\\-={}\\|\\[\\]\\\\:\";'<>\\?,/' \t\r\n"

func CutSentence(sentence string, bEnLeterLowUpperSep bool) (words []string, wordsm map[string]int) {
	if wordm == nil {
		loadwordm()
	}
	// 分词用内部115万词汇,分词细; 返回无重复词汇Map;
	wordsm = make(map[string]int)
	var CnEnPunctSplitRe *regexp.Regexp = regexp.MustCompile("[" + EnPunctNoDotForRegex + cnp + "]+")
	txtls := CnEnPunctSplitRe.Split(sentence, -1)
	for _, txt := range txtls {
		txtu := []rune(txt)
		tseg := []rune{}
		preid := -1
		for ti := 0; ti < len(txtu); ti += 1 {
			tu := txtu[ti]
			if tu == '\x00' {
				continue
			}
			if tu == '-' {
				if len(tseg) > 0 {
					DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
					tseg = tseg[:0]
				}
				if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
					if ti-1 >= 0 && unicode.IsNumber(txtu[ti-1]) {

					} else {
						preid = 1
						tseg = append(tseg, tu)
					}
				}
			} else if tu == '.' {
				if preid == 1 {
					if ti+1 < len(txtu) && unicode.IsNumber(txtu[ti+1]) {
						tseg = append(tseg, tu)
					} else {
						if len(tseg) > 0 {
							DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
							tseg = tseg[:0]
						}
					}
				} else {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
			} else if unicode.IsNumber(tu) {
				if preid != 1 {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 1
				tseg = append(tseg, tu)
			} else if unicode.IsLower(tu) || unicode.IsUpper(tu) {
				if preid != 2 {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 2
				tseg = append(tseg, tu)
				if len(tseg) == 1 {
					if unicode.IsUpper(tu) {
						hasnum := false
						var ti2 int
						for ti2 = ti + 1; ti2 < len(txtu); {
							if unicode.IsUpper(txtu[ti2]) {
								ti2 += 1
							} else if unicode.IsNumber(txtu[ti2]) {
								ti2 += 1
								hasnum = true
							} else {
								break
							}
						}
						if hasnum {
							if ti2 == len(txtu) || ti2 < len(txtu) && !unicode.IsLower(txtu[ti2]) {
								tseg = append(tseg, txtu[ti+1:ti2]...)
								wordsm[string(tseg)] += 1
								tseg = tseg[:0]
								ti = ti2
							}
						}
					}
				}
			} else {
				if preid != 3 {
					if len(tseg) > 0 {
						DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
						tseg = tseg[:0]
					}
				}
				preid = 3
				tseg = append(tseg, tu)
			}
		}
		if len(tseg) > 0 {
			DealCombiWord(preid, tseg, words, wordsm, bEnLeterLowUpperSep)
		}
	}
	return words, wordsm
}

func DealCombiWord(tid int, tseg []rune, words []string, wordsm map[string]int, bEnLeterLowUpperSep bool) {
	switch tid {
	case 1:
		wordsm[string(tseg)] += 1
	case 2:
		//大写开头词，连续大写词分离，第一个是连续小写词分离
		i := 0
		baddwordd := false
	doagain:
		for i < len(tseg) && bEnLeterLowUpperSep {
			if i == 0 {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					wordsm[strings.ToLower(string(kk))] += 1
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						wordsm[strings.ToLower(string(kk[:len(kk)-1]))] += 1
						baddwordd = true
						i -= 1
					} else {
						wordsm[strings.ToLower(string(kk))] += 1
						baddwordd = true
					}
					goto doagain
				}
			} else {
				kk := []rune{}
				kk = append(kk, tseg[i])
				i += 1
				dlower := false
				for i < len(tseg) && unicode.IsLower(tseg[i]) {
					kk = append(kk, tseg[i])
					dlower = true
					i += 1
				}
				if dlower {
					wordsm[strings.ToLower(string(kk))] += 1
					baddwordd = true
					goto doagain
				}
				dupper := false
				for i < len(tseg) && unicode.IsUpper(tseg[i]) {
					kk = append(kk, tseg[i])
					dupper = true
					i += 1
				}
				if dupper {
					if i < len(tseg) {
						wordsm[strings.ToLower(string(kk[:len(kk)-1]))] += 1
						baddwordd = true
						i -= 1
					} else {
						wordsm[strings.ToLower(string(kk))] += 1
						baddwordd = true
					}
					goto doagain
				}
			}
		}
		if baddwordd == false {
			if len(tseg) <= 256 {
				wordsm[strings.ToLower(string(tseg))] += 1
			} else {
				wordsm[strings.ToLower(string(tseg))[:256]] += 1
			}
		}
	case 3:
		cn := []byte(string(tseg))
		for len(cn) > 0 {
			mait := wordm.Prematch(cn)
			maitwds := []string{}
			for mait.Next() {
				maitwds = append(maitwds, s(mait.Key()))
			}
			if len(maitwds) > 0 {
				foundword := maitwds[rand.Intn(len(maitwds))]
				wordsm[foundword] += 1
				cn = cn[len(foundword):]
			} else {
				cnu := []rune(string(cn))
				//if IsChinese([]byte(string([]rune{cnu[0]}))) {
				wordsm[string([]rune{cnu[0]})] += 1
				//}
				cn = []byte(string(cnu[1:]))
			}
		}
	}
}

// OpenURL 用默认浏览器打开网址
func OpenURL(url string) error {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "cmd"
		args = []string{"/c", "start", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	}
	return exec.Command(cmd, args...).Start()
}

func httpUtilJs() {
	http.HandleFunc("/util.js", func(w http.ResponseWriter, r *http.Request) {
		w.Write(U1(jsutil))
	})
}

func Rand[T Sortable](ls []T) {
	for i := 0; i < len(ls)/2; i += 1 {
		pos1 := rand.Intn(len(ls))
		pos2 := rand.Intn(len(ls))
		ls[pos1], ls[pos2] = ls[pos2], ls[pos1]
	}
}

func MemIndexDirHand(dir, port string) error {
	dir = distd(dir)
	idpath := make(map[uint32]string)
	dirname := dina(dir)
	if !(fie(dir + dirname + ".allfiles.flate")) {
		allfiles := []byte{}
		id := uint32(1)
		filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
			path = path[len(dir):]
			allfiles = append(allfiles, U1(path)...)
			allfiles = append(allfiles, '\n')
			idpath[id] = path
			id += 1
			return nil
		})
		allfiles = enflate(allfiles, 9, nil)
		fiw(dir+dirname+".allfiles.flate", allfiles)
	} else {
		ctt := fir(dir + dirname + ".allfiles.flate")
		ctt = deflate(ctt, nil)
		lis := ssp(s(ctt), "\n")
		for i, li := range lis {
			li = strs(li)
			if li == "" {
				continue
			}
			idpath[uint32(i+1)] = li
		}
	}
	word_ids := make(map[string][]uint32)
	cnt := 0
	for i, li := range idpath {
		listr := strs(s(li))
		if listr != "" {
			_, wordsm := CutSentence(listr, false)
			for word, _ := range wordsm {
				ids, bids := word_ids[word]
				if bids {
					word_ids[word] = append(ids, uint32(i))
				} else {
					word_ids[word] = append(make([]uint32, 0, 8), uint32(i))
				}
			}
		}
		cnt += 1
		if cnt%10000 == 0 {
			dpr("idnex count", cnt)
		}
	}
	httpUtilJs()
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/svg")
		w.Write(U1(svgs[34]))
	})
	http.HandleFunc("/open/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		//w.Header().Set("Content-Type", "application/octet-stream")
		//w.Header().Set("Content-Disposition", "attachment;filename=")
		//id := RequestGetParam(r, "id")
		//path, _ := idpath[su(id)]
		path := RequestGetParam(r, "path")
		log.Println("open path:", path)
		OpenWithDefault(dir + path)
	})
	http.HandleFunc("/down/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		//id := RequestGetParam(r, "id")
		//path, _ := idpath[su(id)]
		path := RequestGetParam(r, "path")
		w.Header().Set("Content-Disposition", "attachment;filename="+uden(fina(path)))
		log.Println("download path:", dir+path)
		Range := r.Header.Get("Range")
		if Range == "" {
			ff, ffe := os.OpenFile(dir+path, os.O_RDONLY, 0666)
			if ffe == nil {
				buf := make([]byte, 512*1024)
				endpos, _ := ff.Seek(0, os.SEEK_END)
				ff.Seek(0, os.SEEK_SET)
				w.Header().Set("Content-Range", "bytes 0-"+ds(endpos)+"/"+ds(endpos))
				w.Header().Set("Content-Length", ds(endpos))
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
			}
		} else {
			log.Println("Range", Range)
			Range = Range[strings.Index(Range, "=")+1:]
			RangeLis := strings.Split(Range, "-")
			if len(RangeLis) == 2 {
				fmt.Println("RangeLis", RangeLis)
				RangeStart := sd(RangeLis[0])
				RangeEnd := sd(RangeLis[1])
				ff, ffe := os.OpenFile(dir+path, os.O_RDONLY, 0666)
				if ffe == nil {
					fmt.Println("open file ok")
					endpos, _ := ff.Seek(0, os.SEEK_END)
					ff.Seek(RangeStart, os.SEEK_SET)
					w.Header().Set("Content-Range", "bytes "+ds(RangeStart)+"-"+ds(RangeEnd)+"/"+ds(endpos))
					w.Header().Set("Content-Length", ds(RangeEnd-RangeStart))
					buf := make([]byte, 512*1024)
					totalw := int64(0)
					for i := RangeStart; i < RangeEnd; i += 512 * 1024 {
						rdn := int64(512 * 1024)
						if RangeEnd-RangeStart < 512*1024 {
							rdn = int64(RangeEnd - RangeStart)
						}
						rrdn, rdne := ff.Read(buf[:rdn])
						if rrdn > 0 {
							totalw += int64(rrdn)
							w.Write(buf[:rrdn])
						}
						if rdne != nil {
							break
						}
					}

					ff.Close()
				}
			}
		}
	})
	presearchname := ""
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		searchname := RequestGetParam(r, "q")
		if searchname != "" && searchname != presearchname {
			fia(dir+"search_history.txt", U1(searchname+"\n"))
			presearchname = searchname
		}
		begin := sI(RequestGetParam(r, "begin"))
		randseed := sI(RequestGetParam(r, "rand"))
		if randseed != 0 {
			rand.Seed(i8(randseed))
		}
		_, wordsm := CutSentence(searchname, false)
		idss := [][]uint32{}
		for word, _ := range wordsm {
			ids, bids := word_ids[word]
			if bids {
				idss = append(idss, ids)
			}
		}
		ids := intersect[uint32](u4cmp, idss...)
		qs[uint32](u4cmp, ids)
		if randseed != 0 {
			Rand[uint32](ids)
		}
		dpr("searchname", searchname, "begin", begin, "ids", len(ids), "wordsm", wordsm, "RequestURI", r.RequestURI)
		booklist := ""
		cnt := 0
		pagecnt := 1024
		bsetpagejump := false
		for _, id := range ids {
			cnt += 1
			if cnt > begin {
				//dpr("id", id)
				pa, bpa := idpath[id]
				if bpa {
					booklist += "<div>[<a download target='_blank' href=\"/down/?path=" + pa + "\" >下载</a>]<a download href=\"/open/?path=" + pa + "\" >" + pa + "</a></div>"
				}
				if cnt-begin >= pagecnt {
					booklist += "<div>"
					if cnt-2*pagecnt >= 0 {
						booklist += "<a href=\"/?q=" + searchname + "&begin=" + Is(cnt-2*pagecnt) + "&rand=" + Is(randseed) + "\" >上一页</a>&nbsp;&nbsp;"
					}
					booklist += "<a href=\"/?q=" + searchname + "&begin=" + Is(cnt) + "&rand=" + Is(randseed) + "\" >下一页</a></div>"
					bsetpagejump = true
					break
				}
			}
		}
		if bsetpagejump == false && cnt > pagecnt {
			booklist += "<div>"
			booklist += "<a href=\"/?q=" + searchname + "&begin=" + Is(begin-pagecnt) + "&rand=" + Is(randseed) + "\" >上一页</a>&nbsp;&nbsp;"
		}
		recentlist := ""
		ctt := fir(dir + "search_history.txt")
		searchis := ssp(s(ctt), "\n")
		hism := make(map[string]bool)
		for i := len(searchis) - 1; i >= 0; i -= 1 {
			_, be := hism[searchis[i]]
			if be == false {
				hism[searchis[i]] = true
				recentlist += "<a href='/?q=" + searchis[i] + "&rand=" + ds(time.Now().Unix()) + "'>" + searchis[i] + "</a>&nbsp;&nbsp;"
			}
		}
		html := `<html>
<head>
<title>文件搜索结果</title>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1.0" />
<style>
</style>
<script src='/util.js' type='text/javascript'></script>
</head>
<body>
<h1 style='font-color:blue;'>文件搜索结果</h1>
<form action="/" method="get">
<div>共有文件` + Is(len(idpath)) + `</div>
<input type="text" value="` + searchname + `" name="q" placeholder="关键词" style='font-size:18pt;height:30pt;width:300pt;' ><br>
<input type="hidden" value="0" name="begin">
<input type="hidden" value="` + ds(time.Now().Unix()) + `" name="rand">
<input type="submit" value="搜索" style="font-size:25pt;height:30pt;">
</form>
<br/>
<div>最近:` + recentlist + `</div>
<div>` + booklist + `</div>
</body></html>`
		w.Write([]byte(html))
	})
	return nil
}

func MemIndexDirHttp(dir, port string) error {
	MemIndexDirHand(dir, port)
	go func() {
		time.Sleep(1 * time.Second)
		OpenURL("http://127.0.0.1:" + port)
	}()
	s := &http.Server{
		Addr: ":" + port,
		//Handler:        &MyHandler{},
		ReadTimeout:    60 * time.Second,
		WriteTimeout:   7 * 24 * 3600 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	pr("http server start:" + "http://127.0.0.1:" + port)
	log.Fatal(s.ListenAndServe())
	return nil
}

func MemIndexDirHttps(dir, port string) (er error) {
	MemIndexDirHand(dir, port)
	go func() {
		time.Sleep(1 * time.Second)
		OpenURL("https://127.0.0.1:" + port)
	}()
	s := &http.Server{
		Addr: ":" + port,
		//Handler:        &MyHandler{},
		ReadTimeout:    3600 * time.Second,
		WriteTimeout:   3600 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	pr("https server start:" + "https://127.0.0.1:" + port)
	if fie("httpscer") == false {
		fiw("httpscer", httpscer)
	}
	if fie("httpskey") == false {
		fiw("httpskey", httpskey)
	}
	log.Fatal(s.ListenAndServeTLS(`httpscer`, `httpskey`))
	return er
}

// OpenWithDefault 用系统默认程序打开文件/文件夹
func OpenWithDefault(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		// Windows: start 命令
		cmd = exec.Command("cmd", "/c", "start", "", path)
	case "darwin":
		// macOS: open 命令
		cmd = exec.Command("open", path)
	case "linux":
		// Linux: xdg-open
		cmd = exec.Command("xdg-open", path)
	default:
		return os.ErrInvalid
	}

	cmd.Stderr = nil // 不弹黑窗
	return cmd.Start()
}

func pasep() string {
	return "/"
}
func paossep() string {
	switch runtime.GOOS {
	case "windows":
		return "\\"
	default:
		return "/"
	}
}

// path to os path
func paos(path string) string {
	return regexp.MustCompile("[/\\\\]+").ReplaceAllString(path, paossep())
}

// file copy to file path
func ficp(src, target string) (er error) {
	src = fistd(src)
	target = fistd(target)
	if src == target {
		return e("source target are same:", src)
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	//dpr(oldrmpushf, oldrmpushferr, src)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		if sli(target, "/") != -1 {
			targetdir := target[:sli(target, "/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := padi(target)
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		//dpr(compactrmpushf, compactrmpushfe, target+".wutemp")
		if compactrmpushfe != nil {
			return compactrmpushfe
		}
		endpos, seeke0 := oldrmpushf.Seek(0, os.SEEK_END)
		if seeke0 != nil {
			return seeke0
		}
		if endpos > 0 {
			readbuf := make([]byte, 256*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				n, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					compactrmpushf.Close()
					oldrmpushf.Close()
					os.Remove(target + ".wutemp")
					return readerr
				}
				_, we := compactrmpushf.Write(readbuf[:n])
				if we != nil {
					dpr("Write target error", target)
					return we
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 30 {
					startt = time.Now()
					fmt.Println("FileCopy", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			chte := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if chte != nil {
				er = chte
			}
		}
		cle := compactrmpushf.Close()
		if cle != nil {
			er = cle
		}
		rene := os.Rename(target+".wutemp", target)
		if rene != nil {
			er = rene
		}
		return er
	} else {
		return oldrmpushferr
	}
}

// file move to file path
func fimv(src, target string) (er error) {
	src = fistd(src)
	target = fistd(target)
	if src == target {
		return e("source target are same", src, target)
	}
	targetdir := padi(target)
	os.MkdirAll(targetdir, 0666)
	ore := os.Rename(src, target)
	if ore == nil {
		return nil
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	//dpr(oldrmpushf, oldrmpushferr, src)
	if oldrmpushferr == nil {
		defer oldrmpushf.Close()
		if sli(target, "/") != -1 {
			targetdir := target[:sli(target, "/")]
			os.MkdirAll(targetdir, 0666)
		}
		startt := time.Now()
		tarfdir := padi(target)
		os.MkdirAll(tarfdir, 0666)
		compactrmpushf, compactrmpushfe := os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
		dpr(compactrmpushf, compactrmpushfe, target+".wutemp")
		if compactrmpushfe != nil {
			return compactrmpushfe
		}
		endpos, seeke0 := oldrmpushf.Seek(0, os.SEEK_END)
		if seeke0 != nil {
			return seeke0
		}
		if endpos > 0 {
			readbuf := make([]byte, 256*1024)
			oldrmpushf.Seek(0, os.SEEK_SET)
			totalcp := 0
			for i := int64(0); i < endpos; {
				readlen := int64(len(readbuf))
				if i+readlen > endpos {
					readlen = endpos - i
				}
				n, readerr := oldrmpushf.Read(readbuf[:readlen])
				if readerr != nil {
					compactrmpushf.Close()
					oldrmpushf.Close()
					os.Remove(target + ".wutemp")
					return readerr
				}
				_, we := compactrmpushf.Write(readbuf[:n])
				if we != nil {
					dpr("Write target error", target)
					return we
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 30 {
					startt = time.Now()
					fmt.Println("FileCopy", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			chte := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if chte != nil {
				pl("文件移动错误:", chte)
				er = chte
			}
		}
		cle := compactrmpushf.Close()
		if cle != nil {
			er = cle
		}
		rene := os.Rename(target+".wutemp", target)
		if rene != nil {
			pl("文件移动错误:", rene)
			er = rene
		}
		if er == nil {
			rme := os.Remove(src)
			if rme != nil {
				pl("文件移动错误:", rme)
				er = rme
			}
		}
		return er
	} else {
		return oldrmpushferr
	}
}

func ssi(ss []string, s string) (i int) {
	for _, v := range ss {
		if v == s {
			return i
		}
	}
	return -1
}

// directory search with limit
func disearch(srcroot string, tmmin, tmmax time.Time, smin, smax int64, pathregexre, path_exclude_re, namere, contentregexre *regexp.Regexp, find_file, find_dir, print_found_path bool, maxdeep int, foundfiles *[]string, foundfilesizes *[]int64, foundfileimes *[]int64) (out error) {
	if srcroot=="." || srcroot=="" {
		srcroot=curdir()
	}
	srcroot = distd(srcroot)
	var curdepth, totalcnt, foundcnt int
	return disearchf(srcroot, srcroot, tmmin, tmmax, smin, smax, pathregexre, path_exclude_re, namere, contentregexre, find_file, find_dir, print_found_path, maxdeep, foundfiles, foundfilesizes, foundfileimes, &curdepth, &totalcnt, &foundcnt)
}

// directory search filter
func disearchf(srcroot, srccurdir string, tmmin, tmmax time.Time, smin, smax int64, pathregexre, path_exclude_re, namere, contentregexre *regexp.Regexp, find_file, find_dir, print_found_path bool, maxdeep int, foundfiles *[]string, foundfilesizes *[]int64, foundfileimes *[]int64, curdepth, totalcnt, foundcnt *int) (out error) {
	if srcroot=="." || srcroot=="" {
		srcroot=curdir()
	}
	if curdepth != nil {
		*curdepth += 1
	}
	srcroot = distd(srcroot)
	srccurdir = distd(srccurdir)
	srcsubs, subse := os.ReadDir(srccurdir)
	if subse == nil {
		for _, subfi := range srcsubs {
			if subfi.Name() == "." || subfi.Name() == ".." {
				continue
			}
			dinfo, dinfoe := subfi.Info()
			if dinfoe != nil || dinfo == nil {
				fmt.Println(dinfoe)
				continue
			}
			if subfi.IsDir() {
				if totalcnt!=nil {
					*totalcnt += 1
				}
				bfoundd := false
				if find_dir && dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := srccurdir + subfi.Name() + "/"
					bpathpass := false
					if pathregexre != nil && pathregexre.MatchString(srcfp) {
						bpathpass = true
					}
					if bpathpass == false && namere != nil {
						if namere.MatchString(subfi.Name()) {
							bpathpass = true
						} else {
							bpathpass = false
						}
					}
					if bpathpass == false && namere == nil && pathregexre == nil {
						bpathpass = true
					}
					if bpathpass == true && path_exclude_re != nil {
						if path_exclude_re.MatchString(srcfp) {
							bpathpass = false
						}
					}
					if bpathpass {
						bfoundd = true
						stdpa := pastd(srcfp + PS)
						if print_found_path {
							pr(stdpa)
						}
						if foundfiles != nil {
							*foundfiles = append(*foundfiles, stdpa)
							fst := fistat(stdpa)
							if foundfilesizes != nil {
								*foundfilesizes = append(*foundfilesizes, fst.Size())
							}
							if foundfileimes != nil {
								*foundfileimes = append(*foundfileimes, fst.ModTime().Unix())
							}
						}
						if foundcnt!=nil {
							*foundcnt += 1
						}
					}
				}
				if bfoundd == false && (curdepth == nil || *curdepth < maxdeep) {
					disearchf(srcroot, srccurdir+subfi.Name()+"/", tmmin, tmmax, smin, smax, pathregexre, path_exclude_re, namere, contentregexre, find_file, find_dir, print_found_path, maxdeep, foundfiles, foundfilesizes, foundfileimes, curdepth, totalcnt, foundcnt)
				}
			} else {
				if totalcnt!=nil {
					*totalcnt += 1
				}
				if find_file && dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
					srcfp := srccurdir + subfi.Name()
					bpathpass := false
					if pathregexre != nil && pathregexre.MatchString(srcfp) {
						bpathpass = true
					}
					if bpathpass == false && namere != nil {
						if namere.MatchString(subfi.Name()) {
							bpathpass = true
						} else {
							bpathpass = false
						}
					}
					if bpathpass == false && namere == nil && pathregexre == nil {
						bpathpass = true
					}
					if bpathpass == true && path_exclude_re != nil {
						if path_exclude_re.MatchString(srcfp) {
							bpathpass = false
						}
					}
					if bpathpass {
						if contentregexre == nil {
							stdpa := pastd(srcfp)
							if print_found_path {
								pr(stdpa)
							}
							if foundfiles != nil {
								*foundfiles = append(*foundfiles, pastd(stdpa))
								fst := fistat(stdpa)
								if foundfilesizes != nil {
									*foundfilesizes = append(*foundfilesizes, fst.Size())
								}
								if foundfileimes != nil {
									*foundfileimes = append(*foundfileimes, fst.ModTime().Unix())
								}
							}
							if foundcnt!=nil {
								*foundcnt += 1
							}
						} else {
							disearchCheckFileContent(srcfp, contentregexre, foundfiles, foundfilesizes, foundfileimes, foundcnt, print_found_path)
						}
					}
				}
			}
		}
	}
	return nil
}
func disearchCheckFileContent(src string, ttre *regexp.Regexp, foundfiles *[]string, foundfilesizes *[]int64, foundfileimes *[]int64, foundcnt *int, print_found_path bool) bool {
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
	if oldrmpushferr == nil {
		endpos, _ := oldrmpushf.Seek(0, os.SEEK_END)
		if endpos > 0 {
			oldrmpushf.Seek(0, os.SEEK_SET)
			readbuf := make([]byte, 1024*1024)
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
					stdpa := pastd(src)
					if print_found_path {
						pr(stdpa)
					}
					if foundfiles != nil {
						*foundfiles = append(*foundfiles, stdpa)
						fst, _ := oldrmpushf.Stat()
						if foundfilesizes != nil {
							*foundfilesizes = append(*foundfilesizes, fst.Size())
						}
						if foundfileimes != nil {
							*foundfileimes = append(*foundfileimes, fst.ModTime().Unix())
						}
					}
					if foundcnt!=nil {
						*foundcnt += 1
					}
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

// copy dir
func dicp(srcroot, tarroot string) error {
	return dicpf(srcroot, srcroot, tarroot, tmzero(), tmmax(), 0, i8max, nil, nil, nil, nil)
}

// copy dir with filter;
func dicpf(srcroot, srccurdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, dealfilecnt, foundcnt *int, pathregexre, contentregexre *regexp.Regexp) (er error) {
	srcroot = distd(srcroot)
	srccurdir = distd(srccurdir)
	tarroot = distd(tarroot)
	if srccurdir == tarroot {
		return nil
	}
	srcsubs, subse := os.ReadDir(srccurdir)
	if subse != nil {
		wpr("os.ReadDir error", subse)
		er = subse
	}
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
			er2 := dicpf(srcroot, srccurdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, dealfilecnt, foundcnt, pathregexre, contentregexre)
			if er2 != nil {
				er = er
			}
		} else {
			if dealfilecnt != nil {
				*dealfilecnt += 1
			}
			if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
				srcfp := srccurdir + subfi.Name()
				if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
					if contentregexre == nil {
						tarfp := tarroot + srcfp[len(srcroot):]
						er2 := ficp(srcfp, tarfp)
						if er2 != nil {
							er = er2
						}
						if foundcnt != nil {
							*foundcnt += 1
						}
					} else {
						tarfp := tarroot + srcfp[len(srcroot):]
						er2 := ficpctrx(srcfp, tarfp, contentregexre)
						if er2 != nil {
							er = er2
						}
						if foundcnt != nil {
							*foundcnt += 1
						}
					}
				}
			}
		}
	}
	return er
}

// dir move to dir path
func dimv(dirsrc, dirtar string) error {
	dirsrc = distd(dirsrc)
	dirtar = distd(dirtar)
	return dimvf(dirsrc, dirsrc, dirtar, tmzero(), tmmax(), 0, i8max, nil, nil, nil, nil)
}

// dir move with filter
func dimvf(srcroot, srccurdir, tarroot string, tmmin, tmmax time.Time, smin, smax int64, totalcnt, foundcnt *int, pathregexre, contentregexre *regexp.Regexp) (er error) {
	srcroot = distd(srcroot)
	srccurdir = distd(srccurdir)
	tarroot = distd(tarroot)
	if srccurdir == tarroot {
		return nil
	}
	srcsubs, subse := os.ReadDir(srccurdir)
	if subse != nil {
		er = subse
	}
	for _, subfi := range srcsubs {
		if subfi.Name() == "." || subfi.Name() == ".." {
			continue
		}
		dinfo, dinfoe := subfi.Info()
		if dinfoe != nil {
			dpr(dinfoe)
			er = dinfoe
			continue
		}
		if subfi.IsDir() {
			er2 := dimvf(srcroot, srccurdir+subfi.Name()+"/", tarroot, tmmin, tmmax, smin, smax, totalcnt, foundcnt, pathregexre, contentregexre)
			if er2 != nil {
				er = er2
			}
		} else {
			*totalcnt += 1
			if dinfo.Size() >= smin && dinfo.Size() <= smax && dinfo.ModTime().After(tmmin) && dinfo.ModTime().Before(tmmax) {
				srcfp := srccurdir + subfi.Name()
				if pathregexre == nil || pathregexre != nil && pathregexre.MatchString(srcfp) {
					if contentregexre == nil {
						tarfp := tarroot + srcfp[len(srcroot):]
						if os.Rename(srcfp, tarfp) != nil {
							er2 := fimv(srcfp, tarfp)
							if er2 != nil {
								er = er2
							}
						}
						if foundcnt!=nil {
							*foundcnt += 1
						}
					} else {
						tarfp := tarroot + srcfp[len(srcroot):]
						er2 := fimvctrx(srcfp, tarfp, contentregexre)
						if er2 != nil {
							er = er2
						}
						if foundcnt!=nil {
							*foundcnt += 1
						}
					}
				}
			}
		}
	}
	return er
}

//dir backup with filter
func dibk(srcroot, tarroot string, bimerge, contentcheck, overwritenewer, deletenotexists, backuponlyexists bool,exclude_regex string) (out error) {
	var exclude_regexr *regexp.Regexp
	if exclude_regex!="" {
		exclude_regexr=regexp.MustCompile(exclude_regex)
	}
	if bimerge==false {
		//备份源目录到目标目录
		er:=dibkf(srcroot, srcroot, tarroot , contentcheck, overwritenewer, backuponlyexists ,exclude_regexr)
		if er!=nil {
			return er
		}
		//清楚源目录中没有目标目录中有的文件
		if deletenotexists {
			er=dirmne(srcroot, tarroot, tarroot)
			if er!=nil {
				return er
			}
		}
		return er
	} else {
		//备份源目录到目标目录
		er:=dibkf(srcroot, srcroot, tarroot , contentcheck, false, backuponlyexists ,exclude_regexr)
		if er!=nil {
			return er
		}
		//备份目标目录到源目录
		er=dibkf(tarroot,tarroot, srcroot , contentcheck, false, backuponlyexists ,exclude_regexr)
		if er!=nil {
			return er
		}
		return er
	}
}

//dir remove source have target not have
func dirmne(srcroot, tarroot, tarcurdir string) (er error) {
	srcroot=distd(srcroot)
	tarcurdir=distd(tarcurdir)
	tarroot=distd(tarroot)
	if srcroot == tarroot {
		return nil
	}
	tarsubs, subse := os.ReadDir(tarroot)
	if subse != nil {
		er = subse
	}
	for _, subfi := range tarsubs {
		if subfi.Name() == "." || subfi.Name() == ".." {
			continue
		}
		dinfo, dinfoe := subfi.Info()
		if dinfoe != nil {
			dpr(dinfoe)
			er = dinfoe
			continue
		}
		if subfi.IsDir() {
			tardir:=distd(tarcurdir+dinfo.Name()+"/")
			srcdir:=srcroot+tardir[len(tarroot):]
			if die(srcdir)==false {
				rme:=os.RemoveAll(tardir)
				if rme!=nil {
					pr("删除目录错误",rme,tardir)
				}
			}
			er2:=dirmne(srcroot, tarroot, tardir)
			if er2 != nil {
				er = er2
			}
		} else {
			tarfile:=fistd(tarcurdir+dinfo.Name())
			srcfile:=srcroot+tarfile[len(tarroot):]
			if fie(srcfile)==false {
				rme:=os.Remove(tarfile)
				if rme!=nil {
					pr("删除目录错误",rme,tarfile)
				}
			}
		}
	}
	return er
}

//dir backup with filter
func dibkf(srcroot, srccurdir, tarroot string, contentcheck, overwritenewer, backuponlyexists bool,exclude_regex *regexp.Regexp) (er error) {
	srcroot=distd(srcroot)
	srccurdir=distd(srccurdir)
	tarroot=distd(tarroot)
	if srccurdir == tarroot {
		return nil
	}
	srcsubs, subse := os.ReadDir(srccurdir)
	if subse != nil {
		er = subse
	}
	for _, subfi := range srcsubs {
		if subfi.Name() == "." || subfi.Name() == ".." {
			continue
		}
		dinfo, dinfoe := subfi.Info()
		if dinfoe != nil {
			dpr(dinfoe)
			er = dinfoe
			continue
		}
		if subfi.IsDir() {
			srcdir:=distd(srccurdir+dinfo.Name()+"/")
			if exclude_regex==nil || exclude_regex.MatchString(srcdir)==false {
				tardir:=tarroot+srcdir[len(srcroot):]
				if !die(tardir) {
					os.Mkdir(tardir,0666)
					os.Chtimes(tardir, time.Unix(dinfo.ModTime().Unix(), 0), time.Unix(dinfo.ModTime().Unix(), 0))
				} else if dimt(tardir).Unix()<dimt(srcdir).Unix() {
					os.Chtimes(tardir, time.Unix(dinfo.ModTime().Unix(), 0), time.Unix(dinfo.ModTime().Unix(), 0))
				}
				er2:=dibkf(srcroot, srcdir, tarroot, contentcheck, overwritenewer, backuponlyexists, exclude_regex)
				if er2 != nil {
					er = er2
				}
			}
		} else {
			srcfile:=fistd(srccurdir+dinfo.Name())
			if exclude_regex==nil || exclude_regex.MatchString(srcfile)==false {
				tarfile:=tarroot+srcfile[len(srcroot):]
				tarst,ste:=os.Stat(tarfile)
				if backuponlyexists {
					if fie(tarfile) {
						if tarst.ModTime().Unix()>dinfo.ModTime().Unix() {
							if overwritenewer {
								fibk(srcfile,tarfile)
							}
						}else if tarst.Size()!=dinfo.Size() || tarst.ModTime().Unix()<dinfo.ModTime().Unix() {
							fibk(srcfile,tarfile)
						} else if contentcheck {
							if dinfo.Size()<64*1024*1024 {
								if fisha1(srcfile)!=fisha1(tarfile) {
									fibk(srcfile,tarfile)
								}
							} else {
								bke:=fibk(srcfile,tarfile)
								if bke!=nil {
									pr("文件备份错误, 源文件",srcfile, "到", tarfile)
								}
							}
						}
					}
				}else{
					if ste!=nil {
						fibk(srcfile,tarfile)
					} else {
						if tarst.ModTime().Unix()>dinfo.ModTime().Unix() {
							if overwritenewer {
								fibk(srcfile,tarfile)
							}
						}else if tarst.Size()!=dinfo.Size() || tarst.ModTime().Unix()<dinfo.ModTime().Unix() {
							fibk(srcfile,tarfile)
						} else if contentcheck {
							if dinfo.Size()<64*1024*1024 {
								if fisha1(srcfile)!=fisha1(tarfile) {
									fibk(srcfile,tarfile)
								}
							} else {
								bke:=fibk(srcfile,tarfile)
								if bke!=nil {
									pr("文件备份错误, 源文件",srcfile, "到", tarfile)
								}
							}
						}
					}
				}
			}
		}
	}
	return er
}

//file backup with content compare
func fibkc(src, target string) (er error) {
	if src == target {
		wpr("source target are same", src, target)
		return errors.New("备份文件路径相同")
	}
	target = strings.Replace(target, "\\", "/", -1)
	oldrmpushf, oldrmpushferr := os.OpenFile(src, os.O_RDONLY, 0666)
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
			return compactrmpushfe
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
					return readerr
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
					return we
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
		return nil
	} else {
		return oldrmpushferr
	}
}

//file backup
func fibk(srcfile, tarfile string) (er error) {
	if srcfile == tarfile {
		return errors.New("错误:备份路径相同,"+srcfile)
	}
	srcst,srcste:=os.Stat(srcfile)
	if srcste==nil {
		if srcst.Size()<=64*1024*1024 {
			oldrmpushf, oldrmpushferr := os.OpenFile(srcfile, os.O_RDONLY, 0666)
			if oldrmpushferr == nil {
				defer oldrmpushf.Close()
				targetdir := tarfile[:strings.LastIndex(tarfile, "/")]
				if strings.LastIndex(tarfile, "/") != -1 {
					os.MkdirAll(targetdir, 0666)
				}
				startt := time.Now()
				tarfdir := targetdir
				os.MkdirAll(tarfdir, 0666)
				compactrmpushf, compactrmpushfe := os.OpenFile(tarfile+".wubak", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
				if compactrmpushfe != nil {
					wpr("open target for write error", tarfile)
					return compactrmpushfe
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
							os.Remove(tarfile + ".wubak")
							return readerr
						}
						_, we := compactrmpushf.Write(readbuf[:readlen])
						if we != nil {
							wpr("Write target error", tarfile)
							return we
						}
						i += readlen
						totalcp += int(readlen)
						if time.Now().Unix()-startt.Unix() >= 8 {
							startt = time.Now()
							fmt.Println("BackupFile", srcfile, "to", tarfile, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
							totalcp = 0
						}
					}
				}
				compactrmpushf.Close()
				srcfst, srcfste := oldrmpushf.Stat()
				os.Rename(tarfile+".wubak", tarfile)
				if srcfste == nil {
					os.Chtimes(tarfile, time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
				}
				return nil
			} else {
				return oldrmpushferr
			}
		} else {
			return fibkc(srcfile,tarfile)
		}
	} else {
		return srcste
	}
}

//file backup with content compare and calculate sha1
func fibkcc1(src, target string, bcheck bool) (srcsha1 string, bok bool) {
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

//file backup calculate file sha1
func fibkc1(src, target string, bcheck bool) (srcsha1 string, bok bool) {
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

// file copy with pre content=ct regex test
func ficpctrx(src, target string, precttrx *regexp.Regexp) error {
	if src == target {
		return e("source target are same", src, target)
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
			readbuf := make([]byte, 25*1024)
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
					os.Remove(target + ".wutemp")
					return e("读取文件数据失败", readerr)
				}
				if pass == false {
					if len(precttrx.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							return e("Open target file for write error", compactrmpushfe)
						}
						pass = true
					} else {
						return e("文件头部没有匹配正则表达式")
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					compactrmpushf.Close()
					return e("Write target error", target)
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					fmt.Println("ficpctrx", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Close()
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			er := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if er != nil {
				wpr("修改文件时间失败", target+".wutemp", er)
			}
		}
		rene := os.Rename(target+".wutemp", target)
		if rene != nil {
			pl("文件复制错误", rene)
		}
		return nil
	} else {
		return e("源文件没有打开")
	}
}

// file move content regex
func fimvctrx(src, target string, ttre *regexp.Regexp) (er error) {
	src = fistd(src)
	target = fistd(src)
	if src == target {
		return e("source target are same", src)
	}
	osre := os.Rename(src, target)
	if osre == nil {
		return nil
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
			readbuf := make([]byte, 256*1024)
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
					os.Remove(target + ".wutemp")
					return readerr
				}
				if pass == false {
					if len(ttre.FindAllSubmatchIndex(readbuf[:readlen], 1)) > 0 {
						var compactrmpushfe error
						compactrmpushf, compactrmpushfe = os.OpenFile(target+".wutemp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
						if compactrmpushfe != nil {
							dpr("Open target file for write error", target)
							return compactrmpushfe
						}
						pass = true
					} else {
						return e("content do not match error")
					}
				}
				_, we := compactrmpushf.Write(readbuf[:readlen])
				if we != nil {
					dpr("Write target error", target)
					compactrmpushf.Close()
					return we
				}
				i += readlen
				totalcp += int(readlen)
				if time.Now().Unix()-startt.Unix() >= 8 {
					startt = time.Now()
					fmt.Println("fimvctrx", src, "to", target, "percent", float64(i)/float64(endpos)*100, "%", "speed", float64(totalcp)/(1024*1024)/30, "M/S")
					totalcp = 0
				}
			}
		}
		if compactrmpushf != nil {
			compactrmpushf.Close()
		}
		srcfst, srcfste := oldrmpushf.Stat()
		if srcfste == nil {
			chte := os.Chtimes(target+".wutemp", time.Unix(srcfst.ModTime().Unix(), 0), time.Unix(srcfst.ModTime().Unix(), 0))
			if chte != nil {
				pl("修改文件时间失败", chte)
				er = chte
			}
		}
		ore := os.Rename(target+".wutemp", target)
		if ore != nil {
			pl("重命名文件失败", ore)
			er = ore
		}
		return er
	} else {
		return oldrmpushferr
	}
}

func lktar(linkpath string) string {
	tar, _ := os.Readlink(linkpath)
	return tar
}

// string split any char in sep
func sspa(src, sep string) (out []string) {
	p := 0
	for {
		i := strings.IndexAny(src[p:], sep)
		if i == -1 {
			out = append(out, src[p:])
			break
		}
		out = append(out, src[p:p+i])
		p = p + i + 1
	}
	return out
}

// bytes 1 byte bigendian to integer
func z1be[T Integer](buf []byte) (out T) {
	return T(buf[0])
}

// bytes 2 byte bigendian to Integer
func z2be[T Integer](buf []byte) (out T) {
	return T(binary.BigEndian.Uint16(buf))
}

// bytes 3 byte bigendian to Integer
func z3be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 4)
	bu[0], bu[1], bu[2] = buf[0], buf[1], buf[2]
	return T(binary.BigEndian.Uint32(bu))
}

// bytes 4 byte bigendian to Integer
func z4be[T Integer](buf []byte) (out T) {
	return T(binary.BigEndian.Uint32(buf))
}

// bytes 5 byte bigendian to Integer
func z5be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[0], bu[1], bu[2], bu[3], bu[4] = buf[0], buf[1], buf[2], buf[3], buf[4]
	return T(binary.BigEndian.Uint64(bu))
}

// bytes 6 byte bigendian to Integer
func z6be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[0], bu[1], bu[2], bu[3], bu[4], bu[5] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5]
	return T(binary.BigEndian.Uint64(bu))
}

// bytes 7 byte bigendian to Integer
func z7be[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[0], bu[1], bu[2], bu[3], bu[4], bu[5], bu[6] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5], buf[6]
	return T(binary.BigEndian.Uint64(bu))
}

// bytes 8 byte bigendian to Integer
func z8be[T Integer](buf []byte) (out T) {
	return T(binary.BigEndian.Uint64(buf))
}

// bytes 1 byte bigendian to integer
func z1le[T Integer](buf []byte) (out T) {
	return T(buf[0])
}

// bytes 2 byte bigendian to Integer
func z2le[T Integer](buf []byte) (out T) {
	return T(binary.LittleEndian.Uint16(buf))
}

// bytes 3 byte bigendian to Integer
func z3le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 4)
	bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2]
	return T(binary.LittleEndian.Uint32(bu))
}

// bytes 4 byte bigendian to Integer
func z4le[T Integer](buf []byte) (out T) {
	return T(binary.LittleEndian.Uint32(buf))
}

// bytes 5 byte bigendian to Integer
func z5le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[4], bu[3], bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2], buf[3], buf[4]
	return T(binary.LittleEndian.Uint64(bu))
}

// bytes 6 byte bigendian to Integer
func z6le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[5], bu[4], bu[3], bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5]
	return T(binary.LittleEndian.Uint64(bu))
}

// bytes 7 byte bigendian to Integer
func z7le[T Integer](buf []byte) (out T) {
	bu := make([]byte, 8)
	bu[7], bu[5], bu[4], bu[3], bu[2], bu[1], bu[0] = buf[0], buf[1], buf[2], buf[3], buf[4], buf[5], buf[6]
	return T(binary.LittleEndian.Uint64(bu))
}

// bytes 8 byte bigendian to Integer
func z8le[T Integer](buf []byte) (out T) {
	return T(binary.LittleEndian.Uint64(buf))
}

func zcombi(as ...any) (bs []byte) {
	for _, a := range as {
		switch v := a.(type) {
		case int:
			bs = append(bs, Iz(v)...)
		case int8:
			bs = append(bs, ddz(v)...)
		case int16:
			bs = append(bs, d2z(v)...)
		case int32:
			bs = append(bs, d4z(v)...)
		case int64:
			bs = append(bs, dz(v)...)
		case uint:
			bs = append(bs, Uz(v)...)
		case uint8:
			bs = append(bs, v)
		case uint16:
			bs = append(bs, u2z(v)...)
		case uint32:
			bs = append(bs, u4z(v)...)
		case uint64:
			bs = append(bs, uz(v)...)
		case float32:
			bs = append(bs, f4z(v)...)
		case float64:
			bs = append(bs, fz(v)...)
		case bool:
			if v {
				bs = append(bs, '1')
			} else {
				bs = append(bs, '0')
			}
		case []byte:
			bs = append(bs, v...)
		case string:
			bs = append(bs, U1(v)...)
		case [][]byte:
			bs = append(bs, bytes.Join(v, []byte{})...)
		default:
			E("unsupport type", tn(a))
		}
	}
	return bs
}

func zjoin(va [][]byte, sep any) (out []byte) {
	switch se := sep.(type) {
	case byte:
		return bytes.Join(va, []byte{se})
	case rune:
		return bytes.Join(va, U1(string([]rune{se})))
	case []byte:
		return bytes.Join(va, se)
	default:
		E("bytes join seporate type error", tn(se), se)
	}
	return out
}

// type to id
func tid(a any) int {
	switch a.(type) {
	case int:
		return 1
	case int8:
		return 2
	case int16:
		return 3
	case int32:
		return 4
	case int64:
		return 5
	case uint:
		return 6
	case uint8:
		return 7
	case uint16:
		return 8
	case uint32:
		return 9
	case uint64:
		return 10
	case float32:
		return 11
	case float64:
		return 12
	case bool:
		return 13
	case string:
		return 14
	case []int:
		return 15
	case []int8:
		return 16
	case []int16:
		return 17
	case []int32:
		return 18
	case []int64:
		return 19
	case []uint:
		return 20
	case []uint8:
		return 21
	case []uint16:
		return 22
	case []uint32:
		return 23
	case []uint64:
		return 24
	case []float32:
		return 25
	case []float64:
		return 26
	case []bool:
		return 27
	case []string:
		return 28
	default:
		E("unsupport type", tn(a))
	}
	return -1
}

// pointer address to uint64
func poiu(v interface{}) uint64 {
	switch v.(type) {
	case *int:
		s4s := fmt.Sprintf("%p", v.(*int))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int8:
		s4s := fmt.Sprintf("%p", v.(*int8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int16:
		s4s := fmt.Sprintf("%p", v.(*int16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int32:
		s4s := fmt.Sprintf("%p", v.(*int32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *int64:
		s4s := fmt.Sprintf("%p", v.(*int64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint:
		s4s := fmt.Sprintf("%p", v.(*uint))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint8:
		s4s := fmt.Sprintf("%p", v.(*uint8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint16:
		s4s := fmt.Sprintf("%p", v.(*uint16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint32:
		s4s := fmt.Sprintf("%p", v.(*uint32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *uint64:
		s4s := fmt.Sprintf("%p", v.(*uint64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *float32:
		s4s := fmt.Sprintf("%p", v.(*float32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *float64:
		s4s := fmt.Sprintf("%p", v.(*float64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *bool:
		s4s := fmt.Sprintf("%p", v.(*bool))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case *string:
		s4s := fmt.Sprintf("%p", v.(*string))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int:
		s4s := fmt.Sprintf("%p", v.([]int))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int8:
		s4s := fmt.Sprintf("%p", v.([]int8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int16:
		s4s := fmt.Sprintf("%p", v.([]int16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int32:
		s4s := fmt.Sprintf("%p", v.([]int32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []int64:
		s4s := fmt.Sprintf("%p", v.([]int64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint:
		s4s := fmt.Sprintf("%p", v.([]uint))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint8:
		s4s := fmt.Sprintf("%p", v.([]uint8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint16:
		s4s := fmt.Sprintf("%p", v.([]uint16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint32:
		s4s := fmt.Sprintf("%p", v.([]uint32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []uint64:
		s4s := fmt.Sprintf("%p", v.([]uint64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []float32:
		s4s := fmt.Sprintf("%p", v.([]float32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []float64:
		s4s := fmt.Sprintf("%p", v.([]float64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []bool:
		s4s := fmt.Sprintf("%p", v.([]bool))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case []string:
		s4s := fmt.Sprintf("%p", v.([]string))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int:
		s4s := fmt.Sprintf("%p", v.([][]int))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int8:
		s4s := fmt.Sprintf("%p", v.([][]int8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int16:
		s4s := fmt.Sprintf("%p", v.([][]int16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int32:
		s4s := fmt.Sprintf("%p", v.([][]int32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]int64:
		s4s := fmt.Sprintf("%p", v.([][]int64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint:
		s4s := fmt.Sprintf("%p", v.([][]uint))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint8:
		s4s := fmt.Sprintf("%p", v.([][]uint8))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint16:
		s4s := fmt.Sprintf("%p", v.([][]uint16))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint32:
		s4s := fmt.Sprintf("%p", v.([][]uint32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]uint64:
		s4s := fmt.Sprintf("%p", v.([][]uint64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]float32:
		s4s := fmt.Sprintf("%p", v.([][]float32))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]float64:
		s4s := fmt.Sprintf("%p", v.([][]float64))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]bool:
		s4s := fmt.Sprintf("%p", v.([][]bool))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	case [][]string:
		s4s := fmt.Sprintf("%p", v.([][]string))
		val4val, _ := strconv.ParseUint(s4s[2:], 16, 64)
		return val4val
	default:
		panic("unknow type:" + reflect.TypeOf(v).Name())
	}
	return 0
}

type slicepool struct {
	mu   *sync.Mutex
	pool map[int]*sync.Pool
	size int64
	//errorrcd map[int]string
}

var slicepools sync.Map //=make(map[int]any) //any==slicepool //map[int]*sync.Pool

func smfree[T any](buf []T) {
	if cap(buf) == 0 {
		return
	}
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[I(cap(buf))]
	if b == false {
		tp.(*slicepool).pool[I(cap(buf))] = &sync.Pool{
			New: func() interface{} {
				return make([]int32, cap(buf))
			},
		}
		pool, _ = tp.(*slicepool).pool[I(cap(buf))]
	}
	// oldstack, be := tp.(*slicepool).errorrcd[poiu(buf)]
	// if be == false {
	// 	tp.(*slicepool).errorrcd[poiu(buf)] = FileI4pack(5)
	// } else {
	// 	panic("pool have error",tn(a))
	// }
	pool.Put(buf[:cap(buf)])
	tp.(*slicepool).size -= i8(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
}

func smmake[T any](siz int) []T {
	size := Istep(siz, 512)
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[size]
	if b == false {
		tp.(*slicepool).pool[size] = &sync.Pool{
			New: func() interface{} {
				return make([]T, size)
			},
		}
		pool, _ = tp.(*slicepool).pool[size]
	}
	buf := pool.Get().([]T)
	//delete(tp.(*slicepool), poiu(buf))
	tp.(*slicepool).size += i8(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
	buf = buf[:siz]
	return buf
}

// slice memory make by init size;
func smmakeinit[T any](siz, inisiz int) []T {
	size := Istep(siz, 512)
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[size]
	if b == false {
		tp.(*slicepool).pool[size] = &sync.Pool{
			New: func() interface{} {
				return make([]T, size)
			},
		}
		pool, _ = tp.(*slicepool).pool[size]
	}
	buf := pool.Get().([]T)
	//delete(tp.(*slicepool), poiu(buf))
	tp.(*slicepool).size += i8(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
	if inisiz >= 0 {
		for i := 0; i < inisiz; i += 1 {
			buf[i] = a
		}
		return buf[:inisiz]
	} else {
		return buf[:siz]
	}
}

// slice memory make by step;
func smmakestep[T any](siz, step int) []T {
	var size int = siz
	if siz%step != 0 {
		size += step - siz%step
	}
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	pool, b := tp.(*slicepool).pool[size]
	if b == false {
		tp.(*slicepool).pool[size] = &sync.Pool{
			New: func() interface{} {
				return make([]T, size)
			},
		}
		pool, _ = tp.(*slicepool).pool[size]
	}
	buf := pool.Get().([]T)
	//delete(tp.(*slicepool)., poiu(buf))
	tp.(*slicepool).size += i8(cap(buf) * I(unsafe.Sizeof([1]T{})))
	tp.(*slicepool).mu.Unlock()
	buf = buf[:siz]
	return buf
}

// slice memory using size;
func smusing[T any]() (usingmem int64) {
	var a T
	tp, _ := slicepools.LoadOrStore(tid(a), &slicepool{mu: &sync.Mutex{}, pool: make(map[int]*sync.Pool)})
	tp.(*slicepool).mu.Lock()
	usingms := tp.(*slicepool).size
	tp.(*slicepool).mu.Unlock()
	return usingms
}

// 排列求值
func pm(n, m int) int {
	rl := float64(1)
	for i := n; i > n-m; i-- {
		fmt.Println("i0", i)
		rl *= float64(i)
	}
	return int(rl)
}

// 组合求值
func cb(n, m int) int {
	rl := float64(1)
	for i := n; i > n-m; i-- {
		rl *= float64(i)
	}
	for i := m; i > 1; i-- {
		rl /= float64(i)
	}
	return int(rl)
}

// 乘法原理, mulplicative priciple
func mpdo[T any](do func(vals ...T) error, vals ...[]T) (out error) {
	pos := make([]i4, len(vals))
	for {
		vs := []T{}
		for i := 0; i < len(pos); i += 1 {
			vs = append(vs, vals[i][pos[i]])
		}
		er := do(vs...)
		if er != nil {
			return er
		}
		for i := len(pos) - 1; i >= 0; i -= 1 {
			if i == 0 && pos[i]+1 == li4(vals[0]) {
				goto end
			}
			if pos[i]+1 < li4(vals[i]) {
				pos[i] += 1
				break
			} else {
				pos[i] = 0
			}
		}
	}
end:
	return out
}

// 排列原理, arrage priciple items do func
func apdo[T any](do func(vals ...T) error, n int, vals ...T) error {
	if n <= 0 || len(vals) == 0 || n > len(vals) {
		return e("permutation number or values length less than number error", n)
	}
	curis := make([]int, n)
	for {
		curvals := []T{}
		for _, i := range curis {
			curvals = append(curvals, vals[i])
		}
		er := do(curvals...)
		if er != nil {
			return er
		}
		//curis 总是最后一个加1, 满len(vals)向前进位
		if curis[len(curis)-1]+1 < len(vals) {
			curis[len(curis)-1] += 1
		} else {
			bfull := true
			for i := len(curis) - 1; i >= 0; i -= 1 {
				if curis[i]+1 == len(vals) {
					curis[i] = 0
				} else {
					curis[i] += 1
					bfull = false
					break
				}
			}
			if bfull {
				break
			}
		}
	}
	return nil
}

// 组合原理, combine priciple items do func
func cpdo[T any](do func(vals ...T) error, n int, vals ...T) error {
	if n <= 0 || len(vals) == 0 || n > len(vals) {
		return e("combine number or values length less than number error", n)
	}
	cur := make([]T, n)
	valsi := 0
	for {
		cur = cur[:0]
		tvals := vals[valsi:]
		for i := 0; i < n; i += 1 {
			cur = append(cur, tvals[0])
			tvals = tvals[1:]
		}
		er := do(cur...)
		if er != nil {
			return er
		}
		for _, t := range tvals {
			cur[len(cur)-1] = t
			er := do(cur...)
			if er != nil {
				return er
			}
		}
		valsi += 1
		if len(vals)-valsi < n {
			break
		}
	}
	return nil
}

func Ibis(v I) string {
	return fmt.Sprintf("%b", v)
}
func Ubis(v U) string {
	return fmt.Sprintf("%b", v)
}
func dbis(v i8) string {
	return fmt.Sprintf("%b", v)
}
func ubis(v u8) string {
	return fmt.Sprintf("%b", v)
}

func Ibims(v I) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}
func Ubims(v U) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}
func dbims(v i8) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}
func ubims(v u8) string {
	out := []byte{}
	for i := 63; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}

func nbims[T Integer](v T) string {
	out := []byte{}
	for i := reflect.TypeOf(v).Bits() - 1; i >= 0; i -= 1 {
		if v&(1<<i) != 0 {
			out = append(out, '1')
		} else {
			out = append(out, '0')
		}
	}
	return string(out)
}

// sibling n count do func
func sibndo[T any](vals []T, sibn int, do func(vals ...T) error) error {
	for i := 0; i+sibn <= len(vals); i += 1 {
		do(vals[i : i+sibn]...)
	}
	return nil
}

// fact 计算任意实数 x 的阶乘，包含非整数
// x! = Γ(x+1)
func Factorial(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 1) {
		return math.NaN()
	}

	// 负整数阶乘无意义
	if x < 0 && math.Trunc(x) == x {
		return math.Inf(1)
	}

	// 阶乘 = Gamma(x+1)
	return Gamma1(x + 1)
}

// Gamma 实现伽马函数 Γ(z)，Lanczos 近似
func Gamma1(z float64) float64 {
	if z < 0.5 {
		// 反射公式 Γ(z) = π / (sin(πz) * Γ(1-z))
		return math.Pi / (math.Sin(math.Pi*z) * Gamma1(1-z))
	}

	// Lanczos 系数 g=7, n=9
	p := []float64{
		0.99999999999980993,
		676.5203681218851,
		-1259.1392167224028,
		771.32342877765313,
		-176.61505070917922,
		12.507343278686905,
		-0.13857109526572012,
		9.9843695780195716e-6,
		1.5056327351493116e-7,
	}

	z -= 1
	x := p[0]
	for i := 1; i < len(p); i++ {
		x += p[i] / (z + float64(i))
	}

	t := z + 7.5
	return math.Sqrt(2*math.Pi) * math.Pow(t, z+0.5) * math.Exp(-t) * x
}

// combinate join every element
func join[T any](vs ...any) (o []T) {
	for _, v := range vs {
		switch a := v.(type) {
		case T:
			o = append(o, a)
		case []T:
			o = append(o, a...)
		default:
			E("unsupported type", tn(v), v)
		}
	}
	return o
}

// bytes end lf number set
func zedlfset(v U1, n int) (o U1) {
	lfcnt := 0
	for i := 0; i < len(v); i += 1 {
		if v[i] == '\n' {
			lfcnt += 1
		} else {
			break
		}
	}
	if lfcnt >= n {
		return v[:len(v)-(lfcnt-n)]
	} else {
		return append(v, reuu('\n', n-lfcnt)...)
	}
}
func abis(a any, start, end int) (out s) {
	return s(abiz(a, start, end))
}
func abiz(a any, start, end int) (out U1) {
	switch v := a.(type) {
	case int:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int8:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int16:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int32:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case int64:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint8:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint16:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint32:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case uint64:
		for i := end - 1; i >= 0; i -= 1 {
			if v&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case float32:
		vu := math.Float32bits(v)
		for i := end - 1; i >= 0; i -= 1 {
			if vu&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case float64:
		vu := math.Float64bits(v)
		for i := end - 1; i >= 0; i -= 1 {
			if vu&(1<<i) != 0 {
				out = append(out, '1')
			} else {
				out = append(out, '0')
			}
		}
	case []byte: //bit左0右高
		pos := start / 8
		if start%8 != 0 {
			for i := start % 8; i < 8; i += 1 {
				if v[pos]&(1<<i) != 0 {
					out = append(out, '1')
				} else {
					out = append(out, '0')
				}
			}
			pos += 1
		}
		i := pos
		for ; i < end/8 && i < len(v); i += 1 {
			for j := 0; j < 8; j += 1 {
				if v[i]&(1<<j) != 0 {
					out = append(out, '1')
				} else {
					out = append(out, '0')
				}
			}
		}
		if end%8 != 0 && i < len(v) {
			for j := 0; j < end%8; j += 1 {
				if v[i]&(1<<j) != 0 {
					out = append(out, '1')
				} else {
					out = append(out, '0')
				}
			}
			pos += 1
		}
	}
	return out
}

// bit string to uint64
func bisu(a s) (out u8) {
	for i := 0; i < len(a); i += 1 {
		if a[i] == '1' {
			out |= 1 << (len(a) - i - 1)
		}
	}
	return out
}

// bit string to int64; ball 表示是否是全二进制位, 是全部是时第一位是1表示负数;
func bisd(a s, bsign bool) (out i8) {
	for i := 0; i < len(a); i += 1 {
		if bsign && i == 0 && a[i] == '1' {
			for j := 64 - len(a); j < 64; j += 1 {
				out |= 1 << j
			}
			continue
		}
		if a[i] == '1' {
			out |= 1 << (len(a) - i - 1)
		}
	}
	return out
}

// int64 sign by bit count
func dsin(v i8, n int) (out i8) {
	if v&(1<<(n-1)) != 0 {
		for j := 64 - n; j < 64; j += 1 {
			v |= 1 << j
		}
	}
	return v
}

// int sign by bit count
func Isin(v int, n int) (out int) {
	if v&(1<<(n-1)) != 0 {
		for j := reflect.TypeOf(v).Bits() - n; j < reflect.TypeOf(v).Bits(); j += 1 {
			v |= 1 << j
		}
	}
	return v
}

func bof(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func bof4(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// bool 转换数值都是0假1真,其它也是假
func bonum[T Number](a bool) T {
	if a {
		return 1
	}
	return 0
}

// number slice to string bytes
func NumSliceSZ(a any) []byte {
	var spr U1
	switch a.(type) {
	case []string:
		spr = append(spr, zpslint[string](a)...)
	case [][]string:
		spr = append(spr, zpslint[string](a)...)
	case [][][]string:
		spr = append(spr, zpslint[string](a)...)
	case [][][][]string:
		spr = append(spr, zpslint[string](a)...)
	case []int:
		spr = append(spr, zpslint[int](a)...)
	case [][]int:
		spr = append(spr, zpslint[int](a)...)
	case [][][]int:
		spr = append(spr, zpslint[int](a)...)
	case [][][][]int:
		spr = append(spr, zpslint[int](a)...)
	case []uint:
		spr = append(spr, zpslint[uint](a)...)
	case [][]uint:
		spr = append(spr, zpslint[uint](a)...)
	case [][][]uint:
		spr = append(spr, zpslint[uint](a)...)
	case [][][][]uint:
		spr = append(spr, zpslint[uint](a)...)
	case []int8, [][]int8, [][][]int8, [][][][]int8:
		spr = append(spr, zpslint[int8](a)...)
	case []int16, [][]int16, [][][]int16, [][][][]int16:
		spr = append(spr, zpslint[int16](a)...)
	case []int32, [][]int32, [][][]int32, [][][][]int32:
		spr = append(spr, zpslint[int32](a)...)
	case []int64, [][]int64, [][][]int64, [][][][]int64:
		spr = append(spr, zpslint[int64](a)...)
	case []uint8, [][]uint8, [][][]uint8, [][][][]uint8:
		spr = append(spr, zpslint[uint8](a)...)
	case []uint16, [][]uint16, [][][]uint16, [][][][]uint16:
		spr = append(spr, zpslint[uint16](a)...)
	case []uint32, [][]uint32, [][][]uint32, [][][][]uint32:
		spr = append(spr, zpslint[uint32](a)...)
	case []uint64, [][]uint64, [][][]uint64, [][][][]uint64:
		spr = append(spr, zpslint[uint64](a)...)
	case []float32, [][]float32, [][][]float32, [][][][]float32:
		spr = append(spr, zpslint[float32](a)...)
	case []float64, [][]float64, [][][]float64, [][][][]float64:
		spr = append(spr, zpslint[float64](a)...)
	default:
		E("type error", tn(a), a)
	}
	return spr
}

// bytes print slice not type
func zpslint[T any](a any) (out U1) {
	switch av := a.(type) {
	case []T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte(as(bv))...)
		}
		out = append(out, []byte("}")...)
	case [][]T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte(as(cv))...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][]T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte(as(dv))...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	case [][][][]T:
		out = append(out, []byte("{")...)
		for bi, bv := range av {
			if bi > 0 {
				out = append(out, []byte(",")...)
			}
			out = append(out, []byte("{")...)
			for ci, cv := range bv {
				if ci > 0 {
					out = append(out, []byte(",")...)
				}
				out = append(out, []byte("{")...)
				for di, dv := range cv {
					if di > 0 {
						out = append(out, []byte(",")...)
					}
					out = append(out, []byte("{")...)
					for ei, ev := range dv {
						if ei > 0 {
							out = append(out, []byte(",")...)
						}
						out = append(out, []byte(as(ev))...)
					}
					out = append(out, []byte("}")...)
				}
				out = append(out, []byte("}")...)
			}
			out = append(out, []byte("}")...)
		}
		out = append(out, []byte("}")...)
	default:
		return U1(fmt.Sprintf("%#v", a))
	}
	return out
}

// 平年与闰年每月天数
var monthDays = [][]byte{
	{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}, // 平年
	{31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}, // 闰年
}

// 判断闰年
func isLeap(year uint64) bool {
	if year%400 == 0 {
		return true
	}
	if year%100 == 0 {
		return false
	}
	return year%4 == 0
}

// UTC日期转从1970-01-01 00:00 UTC开始的秒数
func DateWithTagToUTCSecs(year, month, day uint64, utctag byte) (uint64, error) {
	// 简单合法性校验
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("月份非法")
	}
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	if day < 1 || day > u8(md[month-1]) {
		return 0, fmt.Errorf("日期非法")
	}
	var totalDays uint64 = 0
	// 1. 累加 1970 ~ year-1 年的总天数
	for y := u8(1970); y < year; y++ {
		if isLeap(y) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}
	// 2. 累加当年 1月 ~ month-1 月的天数
	for m := u8(0); m < month-1; m++ {
		totalDays += uint64(md[m])
	}
	// 3. 加上日期（日期从1开始，当天0点不加当天整天）
	totalDays += uint64(day - 1)
	// 4. 转秒数
	seconds := totalDays * 86400
	if utctag != 'U' {
		seconds -= LocalTimezoneSecs
	}
	return seconds, nil
}

// UTC日期转从1970-01-01 00:00 UTC开始的秒数
func UTCDateToUTCSecs(year, month, day uint64) (uint64, error) {
	// 简单合法性校验
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("月份非法")
	}
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	if day < 1 || day > u8(md[month-1]) {
		return 0, fmt.Errorf("日期非法")
	}
	var totalDays uint64 = 0
	// 1. 累加 1970 ~ year-1 年的总天数
	for y := u8(1970); y < year; y++ {
		if isLeap(y) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}
	// 2. 累加当年 1月 ~ month-1 月的天数
	for m := u8(0); m < month-1; m++ {
		totalDays += uint64(md[m])
	}
	// 3. 加上日期（日期从1开始，当天0点不加当天整天）
	totalDays += uint64(day - 1)
	// 4. 转秒数
	seconds := totalDays * 86400
	return seconds, nil
}

// 日期转从1970-01-01 00:00 UTC开始的秒数
func LocalDateToUTCSecs(year, month, day uint64) (uint64, error) {
	// 简单合法性校验
	if month < 1 || month > 12 {
		return 0, fmt.Errorf("月份非法")
	}
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	if day < 1 || day > u8(md[month-1]) {
		return 0, fmt.Errorf("日期非法")
	}
	var totalDays uint64 = 0
	// 1. 累加 1970 ~ year-1 年的总天数
	for y := u8(1970); y < year; y++ {
		if isLeap(y) {
			totalDays += 366
		} else {
			totalDays += 365
		}
	}
	// 2. 累加当年 1月 ~ month-1 月的天数
	for m := u8(0); m < month-1; m++ {
		totalDays += uint64(md[m])
	}
	// 3. 加上日期（日期从1开始，当天0点不加当天整天）
	totalDays += uint64(day - 1)
	// 4. 转秒数
	seconds := totalDays*86400 - LocalTimezoneSecs
	if seconds < 0 {
		E("local time error", year, month, day)
	}
	return seconds, nil
}

// UTC秒钟到本地显示时间
func UTCSecsToLocalDate(sec uint64) (year, month, day uint64, week string) {
	sec += LocalTimezoneSecs
	return SecsToDate(sec)
}

// UTC秒到UTC显示时间, 本地秒到本地显示时间, 根据总秒数计算 年、月、日、星期
func SecsToDate(sec uint64) (year, month, day uint64, week string) {
	// 一天总秒数
	const daySec = 24 * 60 * 60
	// 1970-01-01 是星期四
	weekMap := []string{"星期四", "星期五", "星期六", "星期日", "星期一", "星期二", "星期三"}
	// 1. 计算总天数
	days := sec / daySec
	// 2. 计算星期
	weekIdx := days % 7
	week = weekMap[weekIdx]
	// 3. 推算年份
	y := u8(1970)
	for {
		var yDays int
		if isLeap(y) {
			yDays = 366
		} else {
			yDays = 365
		}
		if days >= uint64(yDays) {
			days -= uint64(yDays)
			y++
		} else {
			break
		}
	}
	year = y
	// 4. 推算月份
	md := monthDays[0]
	if isLeap(year) {
		md = monthDays[1]
	}
	m := u8(0)
	for m < 12 {
		mv := uint64(md[m])
		if days >= mv {
			days -= mv
			m++
		} else {
			break
		}
	}
	month = m + 1 // 月份从1开始
	day = uint64(days) + 1
	return
}

// 秒钟后面数值bytes转nanosecond, v不确定能不能append,所以不要append;
func secdotn2nano(v []byte) (uint64, error) {
	if len(v) > 9 {
		return 0, e("number error for second dot time to nanaosecond")
	}
	out := szu(v)
	for i := len(v); i < 9; i += 1 {
		out *= 10
	}
	dpr("secdotn2nano", s(v), out)
	return out, nil
}

func SizeOf(a any) int16 {
	return int16(unsafe.Sizeof(a))
}

func U2sStr(vs []uint16) string {
	us := utf16.Decode(vs)
	return s(us)
}
func Utf16leStr(b []byte) string {
	// 1. 按字节数转 uint16
	u16s := make([]uint16, len(b)/2)
	for i := 0; i < len(u16s); i++ {
		u16s[i] = binary.LittleEndian.Uint16(b[i*2:])
	}
	// 2. UTF-16 解码为 rune
	runes := utf16.Decode(u16s)
	// 3. rune 强转 string 就是最终字符串
	return string(runes)
}
func Utf16beStr(b []byte) string {
	// 1. 按字节数转 uint16
	u16s := make([]uint16, len(b)/2)
	for i := 0; i < len(u16s); i++ {
		u16s[i] = binary.BigEndian.Uint16(b[i*2:])
	}
	// 2. UTF-16 解码为 rune
	runes := utf16.Decode(u16s)
	// 3. rune 强转 string 就是最终字符串
	return string(runes)
}
func StrUtf16(v string) (b []uint16) {
	// 1. 按字节数转 uint16
	return utf16.Encode([]rune(v))
}
func StrUtf16le(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := utf16.Encode([]rune(v))
	for _, v := range vs {
		b = append(b, u1(v))
		b = append(b, u1(v>>8))
	}
	return b
}
func StrUtf16be(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := utf16.Encode([]rune(v))
	for _, v := range vs {
		b = append(b, u1(v>>8))
		b = append(b, u1(v))
	}
	return b
}
func I4sStr(v []int32) string {
	return s(v)
}
func U4sStr(vs []uint32) string {
	var rss []int32
	for _, v := range vs {
		rss = append(rss, int32(v))
	}
	return s(rss)
}
func Utf16leRunes(vs []uint16) []int32 {
	var rss []int32
	for i := 0; i < len(vs); i += 1 {
		if vs[i] >= 0xd800 {
			rss = append(rss, (int32(vs[i]-0xdc00)&0x3FF)+(int32(vs[i+1]-0xd800)<<10))
			i += 1
		} else {
			rss = append(rss, int32(vs[i]))
		}
	}
	return rss
}
func Utf16beRunes(vs []uint16) []int32 {
	var rss []int32
	for i := 0; i < len(vs); i += 1 {
		if vs[i] >= 0xd800 {
			rss = append(rss, (int32(vs[i]-0xd800)<<10)+(int32(vs[i+1]-0xdc00)&0x3FF))
			i += 1
		} else {
			rss = append(rss, int32(vs[i]))
		}
	}
	return rss
}
func U4sRunes(vs []uint32) []int32 {
	var rss []int32
	for _, v := range vs {
		rss = append(rss, int32(v))
	}
	return rss
}
func Utf32leStr(b []byte) string {
	// 1. 按字节数转 uint16
	u32s := make([]int32, len(b)/4)
	for i := 0; i < len(u32s); i++ {
		u32s[i] = int32(binary.LittleEndian.Uint32(b[i*4:]))
	}
	// 2. rune 强转 string 就是最终字符串
	return string(u32s)
}
func Utf32beStr(b []byte) string {
	// 1. 按字节数转 uint16
	u32s := make([]int32, len(b)/4)
	for i := 0; i < len(u32s); i++ {
		u32s[i] = int32(binary.BigEndian.Uint32(b[i*4:]))
	}
	// 2. rune 强转 string 就是最终字符串
	return string(u32s)
}
func StrUtf32(v string) (b []int32) {
	// 1. 按字节数转 uint16
	return []rune(v)
}
func StrUtf32le(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := []rune(v)
	for _, v := range vs {
		b = append(b, u1(v))
		b = append(b, u1(v>>8))
		b = append(b, u1(v>>16))
		b = append(b, u1(v>>24))
	}
	return b
}
func StrUtf32be(v string) (b []byte) {
	// 1. 按字节数转 uint16
	vs := []rune(v)
	for _, v := range vs {
		b = append(b, u1(v>>24))
		b = append(b, u1(v>>16))
		b = append(b, u1(v>>8))
		b = append(b, u1(v))
	}
	return b
}

func capd(v any) int64 {
	return int64(reflect.ValueOf(v).Cap())
}

func capd4(v any) int32 {
	return int32(reflect.ValueOf(v).Cap())
}

func capd2(v any) int16 {
	return int16(reflect.ValueOf(v).Cap())
}

func capdd(v any) int8 {
	return int8(reflect.ValueOf(v).Cap())
}

func capu(v any) uint64 {
	return uint64(reflect.ValueOf(v).Cap())
}

func capu4(v any) uint32 {
	return uint32(reflect.ValueOf(v).Cap())
}

func capu2(v any) uint16 {
	return uint16(reflect.ValueOf(v).Cap())
}

func capuu(v any) uint8 {
	return uint8(reflect.ValueOf(v).Cap())
}

// fibFast 快速倍增 O(logn)，F(0)=0, F(1)=1
func fibFast(n int64) uint64 {
	var dfs func(int64) (uint64, uint64)
	dfs = func(n int64) (uint64, uint64) {
		if n == 0 {
			return 0, 1
		}
		a, b := dfs(n >> 1)
		c := a * (2*b - a)
		abv := a*a + b*b
		if n&1 == 1 {
			return abv, c + abv
		}
		return c, abv
	}
	val0, _ := dfs(n)
	return val0
}

// FibBig 快速倍增 + 大整数，O(logn)
func fibBig(n int64) *big.Int {
	var dfs func(int64) (*big.Int, *big.Int)
	zero := big.NewInt(0)
	one := big.NewInt(1)

	dfs = func(n int64) (*big.Int, *big.Int) {
		if n == 0 {
			return zero, one
		}
		a, b := dfs(n >> 1)

		// c = a*(2b - a)
		twoB := new(big.Int).Lsh(b, 1)
		twoB.Sub(twoB, a)
		c := new(big.Int).Mul(a, twoB)

		// abv = a² + b²
		a2 := new(big.Int).Mul(a, a)
		b2 := new(big.Int).Mul(b, b)
		abv := new(big.Int).Add(a2, b2)

		if n&1 == 1 {
			sum := new(big.Int).Add(c, abv)
			return abv, sum
		}
		return c, abv
	}
	val0, _ := dfs(n)
	return val0
}

// StieltjesGamma 快速计算第n个斯蒂尔杰斯常数 γₙ
// 收敛加速，默认精度 1e-12，n ≥ 0
func StieltjesGamma(n i8) float64 {
	if n < 0 {
		return math.NaN()
	}

	// 分界点：小项直接求和，大项渐近收尾
	const split = 800
	sum := 0.0

	// 1. 有限项精确求和
	for k := 1; k <= split; k++ {
		lk := math.Log(float64(k))
		sum += math.Pow(lk, float64(n)) / float64(k)
	}

	// 2. 渐近余项校正（替代无穷求和，极速收敛）
	L := math.Log(split)
	m := float64(n)
	next := m + 1

	// 主尾项
	term := math.Pow(L, next) / next

	// 一阶欧拉麦克劳林修正项（大幅提升精度）
	corr := 0.5 * math.Pow(L, m) / float64(split)

	return sum - term + corr
}

func snumq(a string) (b bool) {
	if len(a) == 0 {
		return false
	}
	for _, c := range a {
		if !(c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// decode hex text or file
func dehextf(hexa string) (out []byte) {
	hexstr := hexa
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
		return zv
	} else if si(hexstr, " ") != -1 {
		ls := ssp(hexstr, " ")
		zv := []byte{}
		for _, he := range ls {
			he = strs(he)
			he = strr(he, "[{()}],")
			he = strl(he, "[{()}]0x,")
			zv = append(zv, byte(hI(he)))
		}
		return zv
	} else {
		zv := []byte{}
		hexstr = str(hexstr, "[{()}]0x,")
		for i := 0; i+2 < len(hexstr); i += 2 {
			if hexstr[i] >= '0' && hexstr[i] <= '9' || hexstr[i] >= 'a' && hexstr[i] <= 'f' || hexstr[i] >= 'A' && hexstr[i] <= 'F' {
				zv = append(zv, byte(hI(hexstr[i:i+2])))
			}
		}
		return zv
	}
}

// Sort 入口函数
func Sort[T any](a []T, cmpf func(a, b T) int, shiftf func(i, j int)) {
	n := len(a)
	if n <= 1 {
		return
	}
	// 最大递归深度：log2(n) * 2
	maxDepth := bits.Len(uint(n)) * 2
	introSort(a, 0, n, maxDepth, cmpf, shiftf)
}

// introSort 主逻辑：快排+堆排序兜底
func introSort[T any](a []T, lo, hi, depth int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	for {
		size := hi - lo
		// 小数组直接插入排序
		if size <= 12 {
			insertionSort(a, lo, hi, cmpf, shiftf)
			return
		}
		// 递归过深切换堆排序
		if depth == 0 {
			heapSort(a, lo, hi, cmpf, shiftf)
			return
		}
		depth--

		// 三数取中选基准，优化有序数组性能
		mid := lo + (size >> 1)
		median3(a, lo, mid, hi-1, cmpf, shiftf)
		pivot := partition(a, lo, hi-1, cmpf, shiftf)

		// 尾递归优化：短段递归、长段循环，减少栈开销
		introSort(a, pivot+1, hi, depth, cmpf, shiftf)
		hi = pivot
	}
}

// 插入排序：短数组极快
func insertionSort[T any](a []T, lo, hi int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	for i := lo + 1; i < hi; i++ {
		for j := i; j > lo && cmpf(a[j], a[j-1]) < 0; j-- {
			a[j], a[j-1] = a[j-1], a[j]
			if shiftf != nil {
				shiftf(j, j-1)
			}
		}
	}
}

// 堆排序：最坏O(n log n)兜底
func heapSort[T any](a []T, lo, hi int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	n := hi - lo
	// 建堆
	for i := n/2 - 1; i >= 0; i-- {
		siftDown(a, i, n, lo, cmpf, shiftf)
	}
	// 出堆
	for i := n - 1; i > 0; i-- {
		a[lo], a[lo+i] = a[lo+i], a[lo]
		siftDown(a, 0, i, lo, cmpf, shiftf)
	}
}

func siftDown[T any](a []T, root, n, lo int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	for {
		left := root*2 + 1
		if left >= n {
			break
		}
		child := left
		if right := left + 1; right < n && cmpf(a[lo+left], a[lo+right]) < 0 {
			child = right
		}
		if cmpf(a[lo+root], a[lo+child]) >= 0 {
			break
		}
		a[lo+root], a[lo+child] = a[lo+child], a[lo+root]
		if shiftf != nil {
			shiftf(lo+root, lo+child)
		}
		root = child
	}
}

// 三数取中优化基准
func median3[T any](a []T, l, m, r int, cmpf func(a, b T) int, shiftf func(i, j int)) {
	if cmpf(a[m], a[l]) < 0 {
		a[l], a[m] = a[m], a[l]
		if shiftf != nil {
			shiftf(l, m)
		}
	}
	if cmpf(a[r], a[m]) < 0 {
		a[m], a[r] = a[r], a[m]
		if shiftf != nil {
			shiftf(m, r)
		}
	}
	if cmpf(a[m], a[l]) < 0 {
		a[l], a[m] = a[m], a[l]
		if shiftf != nil {
			shiftf(l, m)
		}
	}
	// 基准放到r-1位置，分区时直接取用
	a[m], a[r-1] = a[r-1], a[m]
}

// Lomuto 分区
func partition[T any](a []T, l, r int, cmpf func(a, b T) int, shiftf func(i, j int)) int {
	pivot := a[r-1]
	i := l
	for j := l; j < r-1; j++ {
		if cmpf(a[j], pivot) < 0 {
			a[i], a[j] = a[j], a[i]
			if shiftf != nil {
				shiftf(i, j)
			}
			i++
		}
	}
	a[i], a[r-1] = a[r-1], a[i]
	return i
}

/*
//slice value serial; 可以+;

//unique value set; 可以+-

//1层 hash addr, 2层 名字地址列表 3层 名字数据

type NumKey[T Number] struct {

}
func OpenNumKey[T Number](path string) (nk *NumKey) {
	nk=&NumKey{}

	return nk
}
func (nk *NumKey[T])Add(num T) {

}
func (nk *NumKey[T])Del(num T) (ok bool) {

}
func (nk *NumKey[T])Exist(num T) (ok bool) {

}
func (nk *NumKey[T])Save() (ok bool) {

}




//(1bit log add or del)(other bitds number)
type LogKey[T any] struct {
	vals []T
	beglen int
}

func OpenLogNumKey[T any](lognumkeypath string) (lk *LogKey) {
	lk=&LogKey[T]{}
	fh:=openf(lognumkeypath)
	if fh!=nil {
		pos:=0
		for {
			var gobdatalen [4]byte
			n1,rde1:=fh.Read(gobdatalen)
			if rde1==nil {
				gl:=zu4(gobdatalen)
				buf:=make([]byte, gl)
				n2,rde2=fh.Read(buf)
				if rde2==nil {
					pos+=n1+n2
					var rl []T
					gob.NewDecoder(bytes.NewReader(buf)).Decode(&rl)
					lk.vals=append(lk.vals, rl...)
				}else{
					fh.Truncate(pos)
					break
				}
			}else{
				fh.Truncate(pos)
				break
			}
		}
	}
	return lk
}

func (lk *LogKey[T]) Add(key T) {
	lk.vals=append(lk.vals, key)
}

func (lk *LogKey[T]) Del(key T) {

}

func (lk *LogKey[T]) Exist(key T) {

}

func (lk *LogKey[T]) Sort() (out []T) {

}

func (lk *LogKey[T]) Save() (er error) {

}

func (lk *LogKey[T]) Rewrite() (er error) {

}


type LogKeyValue struct {

}

func (lkv *LogKeyValue)Add(key )








*/

func htmtxt(htmlsource any) (text []byte) {
	var in_text_u8 []byte
	switch hs := htmlsource.(type) {
	case string:
		in_text_u8 = []byte(hs)
	case []byte:
		in_text_u8 = hs
	default:
		E("error type", tn(htmlsource), htmlsource)
	}
	out_text_u8 := make([]byte, 0, 4096)
	for i := 0; i < len(in_text_u8); i++ {
		switch in_text_u8[i] {
		case '<':
			i++
			tagname := make([]byte, 0, 12)
			var bendtag bool
			var bsingletag bool
			var srcval string
			if bytes.HasPrefix(in_text_u8[i:], []byte("!--")) {
				i = i + bytes.Index(in_text_u8[i:], []byte("-->")) + 2
			} else {
				for i < len(in_text_u8) && (in_text_u8[i] == ' ' || in_text_u8[i] == '\r' || in_text_u8[i] == '\n' || in_text_u8[i] == '\t') {
					i++
				}
				if i < len(in_text_u8) && bytes.HasPrefix(in_text_u8[i:], []byte("/")) {
					bendtag = true
					i += 1
				}
				for i < len(in_text_u8) && !ruisa(rune(in_text_u8[i])) {
					i++
				}
				for i < len(in_text_u8) && (ruisa(rune(in_text_u8[i])) || unicode.IsDigit(rune(in_text_u8[i]))) {
					tagname = append(tagname, byte(unicode.ToLower(rune(in_text_u8[i]))))
					i++
				}

				var attrname, attrval []byte
				preIsAttrNme := false
				for i < len(in_text_u8) {
					if preIsAttrNme == false && ruisa(rune(in_text_u8[i])) {
						attrname = attrname[:0]
						for i < len(in_text_u8) && (ruisa(rune(in_text_u8[i])) || unicode.IsDigit(rune(in_text_u8[i]))) {
							attrname = append(attrname, in_text_u8[i])
							i++
						}
						preIsAttrNme = true
					} else if in_text_u8[i] == ' ' || in_text_u8[i] == '\r' || in_text_u8[i] == '\n' || in_text_u8[i] == '\t' {
						i += 1
						continue
					} else if in_text_u8[i] == '=' {
						i++
					} else if preIsAttrNme == true && ruisa(rune(in_text_u8[i])) || unicode.IsDigit(rune(in_text_u8[i])) {
						attrval = attrval[:0]
						for i < len(in_text_u8) && !(in_text_u8[i] == ' ' || in_text_u8[i] == '>') {
							attrval = append(attrval, in_text_u8[i])
							i++
						}
						if i < len(in_text_u8) && (in_text_u8[i] == ' ' || in_text_u8[i] == '>') {
							i++
						}
						if string(attrname) == "src" {
							srcval = string(attrval)
						}
						preIsAttrNme = false
					} else if in_text_u8[i] == '\'' {
						attrval = attrval[:0]
						i++
						for i < len(in_text_u8) && !(in_text_u8[i] == '\'' || in_text_u8[i] == '>') {
							attrval = append(attrval, in_text_u8[i])
							i++
						}
						if i < len(in_text_u8) && (in_text_u8[i] == '\'' || in_text_u8[i] == '>') {
							i++
						}
						if string(attrname) == "src" {
							srcval = string(attrval)
						}
						preIsAttrNme = false
					} else if in_text_u8[i] == '"' {
						attrval = attrval[:0]
						i++
						for i < len(in_text_u8) && !(in_text_u8[i] == '"' || in_text_u8[i] == '>') {
							attrval = append(attrval, in_text_u8[i])
							i++
						}
						if i < len(in_text_u8) && (in_text_u8[i] == '"' || in_text_u8[i] == '>') {
							i++
						}
						if string(attrname) == "src" {
							srcval = string(attrval)
						}
						preIsAttrNme = false
					} else if in_text_u8[i] == '/' {
						i++
						bsingletag = true
					} else if in_text_u8[i] != '>' {
						i++
						preIsAttrNme = false
					} else {
						break
					}
				}
				if srcval != "" {
					out_text_u8 = append(out_text_u8, []byte("["+s(tagname)+":"+srcval+"]")...)
				}
				if false {
					panic(srcval)
				}
			}
			if bsingletag {
				bendtag = true
			}
			if bendtag == false && (string(tagname) == "style" || string(tagname) == "script") {
				for i < len(in_text_u8) {
					if i+8 < len(in_text_u8) && zcmpi(in_text_u8[i:i+8], []byte("</style>")) || i+9 < len(in_text_u8) && zcmpi(in_text_u8[i:i+9], []byte("</script>")) { // || i+11 < len(in_text_u8) && zcmpi(in_text_u8[i:i+11], []byte("</textarea>")) {
						i = i + bytes.Index(in_text_u8[i:], []byte{'>'})
						break
					} else {
						i++
					}
				}
			}
			if bendtag == true {
				switch string(tagname) {
				case "a", "label", "span":
					out_text_u8 = append(out_text_u8, ' ')
				case "td":
					out_text_u8 = append(out_text_u8, '\t')
				case "br", "tr", "p", "div", "li", "table", "address", "article", "aside", "datalist", "option", "dl", "i1", "dt", "form", "h1", "h2", "h3", "h4", "h5", "h6", "hr", "tbody", "select", "textarea", "title", "pre", "footer", "frame", "iframe", "data":
					out_text_u8 = append(out_text_u8, '\n')
				case "input":
					out_text_u8 = append(out_text_u8, U1("[input]")...)
				case "submit":
					out_text_u8 = append(out_text_u8, U1("[submit]")...)
				case "button":
					out_text_u8 = append(out_text_u8, U1("[button]")...)
				}
			} else {
				switch string(tagname) {
				case "br", "tr", "p", "div", "li", "table", "address", "article", "aside", "datalist", "option", "dl", "i1", "dt", "form", "h1", "h2", "h3", "h4", "h5", "h6", "hr", "tbody", "select", "textarea", "title", "pre", "footer", "frame", "iframe", "data":
					out_text_u8 = append(out_text_u8, '\n')
				case "a", "span":
					out_text_u8 = append(out_text_u8, ' ')
				}
			}
			continue
		case '>':
			continue
		case '&':
			htmlsymval := make([]byte, 0)
			if i+1 < len(in_text_u8) && in_text_u8[i+1] == '#' {
				if i+2 < len(in_text_u8) && unicode.ToLower(rune(in_text_u8[i+2])) == 'x' {
					htmlsymval = make([]byte, 0)
					htmlsymval = append(htmlsymval, []byte("&#x")...)
					i += 3
					for i < len(in_text_u8) {
						if unicode.ToLower(rune(in_text_u8[i])) >= 'a' && unicode.ToLower(rune(in_text_u8[i])) <= 'f' || unicode.ToLower(rune(in_text_u8[i])) >= '0' && unicode.ToLower(rune(in_text_u8[i])) <= '9' {
							htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
							i++
						} else {
							if in_text_u8[i] == ';' {
								htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
								i++
							}
							break
						}
						if len(htmlsymval) > MAXHTMLNAMETAG {
							break
						}
					}

					spechval, bspechval := specialcharmap.Load(string(htmlsymval))
					if bspechval {
						out_text_u8 = append(out_text_u8, []byte(spechval.(string))...)
					} else {
						indnumsym := bytes.Index(htmlsymval, []byte{byte('#')})
						indsemicolon := bytes.Index(htmlsymval, []byte{byte(';')})
						if indnumsym != -1 && indsemicolon != -1 && indnumsym < indsemicolon {
							hexnum := htmlsymval[indnumsym+2 : indsemicolon]
							ucode, _ := strconv.ParseInt(string(hexnum), 16, 32)
							ucode2 := rune(ucode)
							out_text_u8 = append(out_text_u8, []byte(string(ucode2))...)
						} else {
							out_text_u8 = append(out_text_u8, []byte(htmlsymval)...)
						}
					}
				} else {
					htmlsymval = make([]byte, 0, 8)
					htmlsymval = append(htmlsymval, []byte("&#")...)
					i += 2
					for i < len(in_text_u8) {
						if unicode.ToLower(rune(in_text_u8[i])) >= '0' && unicode.ToLower(rune(in_text_u8[i])) <= '9' {
							htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
							i++
						} else {
							if in_text_u8[i] == ';' {
								htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
								i++
							}
							break
						}
						if len(htmlsymval) > MAXHTMLNAMETAG {
							break
						}
					}

					spechrval, bspechrval := specialcharmap.Load(string(htmlsymval))
					if bspechrval {
						out_text_u8 = append(out_text_u8, spechrval.(string)...)
					} else {
						if bytes.Index(htmlsymval, []byte{byte('#')}) != -1 && bytes.Index(htmlsymval, []byte{byte(';')}) != -1 {
							codenum := htmlsymval[bytes.Index(htmlsymval, []byte{byte('#')})+1 : bytes.Index(htmlsymval, []byte{byte(';')})]
							ucode, _ := strconv.ParseInt(string(codenum), 10, 32)
							ucode2 := rune(ucode)
							out_text_u8 = append(out_text_u8, []byte(string(ucode2))...)
						}
					}
				}
			} else {
				htmlsymval = make([]byte, 0)
				htmlsymval = append(htmlsymval, '&')
				i++
				for i < len(in_text_u8) {
					if in_text_u8[i] >= 0x61 && in_text_u8[i] <= 0x7a || in_text_u8[i] >= 0x41 && in_text_u8[i] <= 0x5a || in_text_u8[i] >= 0x30 && in_text_u8[i] <= 0x39 {
						htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
						i++
						if len(htmlsymval) > MAXHTMLNAMETAG {
							break
						}
					} else {
						if in_text_u8[i] == ';' {
							htmlsymval = append(htmlsymval, byte(unicode.ToLower(rune(in_text_u8[i]))))
							i++
						}
						break
					}
				}
				spechrval, bspechrval := specialcharmap.Load(string(htmlsymval))
				if bspechrval {
					out_text_u8 = append(out_text_u8, []byte(spechrval.(string))...)
				} else {
					out_text_u8 = append(out_text_u8, htmlsymval...)
				}
			}
			i-- //避免for ++ 越过
			break
		default:
			out_text_u8 = append(out_text_u8, in_text_u8[i])
		}
	}
	out_text_u8 = regexp.MustCompile("[\r\n]+\\s*[\r\n]+").ReplaceAll(out_text_u8, U1("\n"))
	out_text_u8 = regexp.MustCompile(" {2,}").ReplaceAll(out_text_u8, U1(" "))
	return out_text_u8
}

func HtmlLinks(pagehtml []byte, pageurl string) map[string]bool {
	atagre := regexp.MustCompile("(?ism)<a\\s+[^>]*href=([^> \\t]+)[^>]*>.*?</a>")
	maes := atagre.FindAllSubmatchIndex(pagehtml, -1)
	urlset := make(map[string]bool, 0)
	for i := len(maes) - 1; i >= 0; i -= 1 {
		urlstr := string(pagehtml[maes[i][2]:maes[i][3]])
		if urlstr[0] == '\'' {
			urlstr = urlstr[1:]
			if strings.Index(urlstr, "'") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, "'")]
			} else if strings.Index(urlstr, " ") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, " ")]
			} else if strings.Index(urlstr, ">") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, ">")]
			}
		} else if urlstr[0] == '"' {
			urlstr = urlstr[1:]
			if strings.Index(urlstr, "\"") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, "\"")]
			} else if strings.Index(urlstr, " ") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, " ")]
			} else if strings.Index(urlstr, ">") != -1 {
				urlstr = urlstr[0:strings.Index(urlstr, ">")]
			}
		}
		fullurl := UrlAbs(urlstr, pageurl)
		if spre(fullurl, "http://") || spre(fullurl, "https://") {
			urlset[string(fullurl)] = true
		}
	}
	return urlset
}

func FileRemoveLineByFileLines(filesrc, remove_lines_file string) (rllines []string) {
	ctt1 := fir(filesrc)
	ctt2 := fir(remove_lines_file)
	return StringRemoveLineByStringLines(s(ctt1), s(ctt2))
}
func StringRemoveLineByStringLines(linessrc, rmlines string) (rllines []string) {
	lissrc := ssp(linessrc, "\n")
	rmlis := ssp(rmlines, "\n")
	return StringsRemoveLineByStringsLines(lissrc, rmlis)
}
func StringsRemoveLineByStringsLines(lissrc, rmlis []string) (rllines []string) {
	rmlism := map[string]bool{}
	for _, li := range rmlis {
		rmlism[li] = true
	}
	for _, li := range lissrc {
		_, be := rmlism[li]
		if be == false {
			rllines = append(rllines, li)
		}
	}
	return rllines
}

type MdcSrcReader struct {
	fh *os.File
	rd *bufio.Reader
}

func NewMdxSourceReader(path string) (mrd *MdcSrcReader) {
	mrd = &MdcSrcReader{}
	mrd.fh, _ = os.OpenFile(path, os.O_RDONLY, 0666)
	mrd.rd = bufio.NewReader(mrd.fh)
	return mrd
}

func (mrd *MdcSrcReader) ReadTitle() (tit []byte) {
	line, er := mrd.rd.ReadBytes('\n')
	if er == nil {
		return bytes.TrimRight(line, "\n")
	}
	return nil
}
func (mrd *MdcSrcReader) ReadContentHtml() (ctthtml []byte) {
	for {
		line, er := mrd.rd.ReadBytes('\n')
		line = bytes.TrimRight(line, "\r\n")
		if bytes.Compare(line, []byte("</>")) == 0 || er != nil {
			return ctthtml
		} else {
			ctthtml = append(ctthtml, line...)
			ctthtml = append(ctthtml, '\n')
		}
	}
}
func (mrd *MdcSrcReader) ReadContentText() (ctttext []byte) {
	text := htmtxt(mrd.ReadContentHtml())
	text = regexp.MustCompile("\\s*\n\\s*").ReplaceAll(text, []byte("\n"))
	return text
}
func (mrd *MdcSrcReader) Close() {
	mrd.fh.Close()
}

func DictWordsLineLeftSlashToAll(path string) {
	nf := opennewf(path)
	nfrd := bufio.NewReader(nf)
	nf2 := opennewf(path + "_noleftslash_word.txt")
	for {
		tit, er := nfrd.ReadBytes('\n')
		if er != nil {
			break
		}
		tit = bytes.Trim(tit, "\r\n\t ")
		allwords := []string{}
		words := strings.Split(s(tit), " ")
		for wi, word := range words {
			if strings.Index(word, "/") != -1 {
				subwords := strings.Split(word, "/")
				for _, wo := range subwords {
					tempwords := []string{}
					tempwords = append(tempwords, words[:wi]...)
					tempwords = append(tempwords, wo)
					tempwords = append(tempwords, words[wi+1:]...)
					allwords = append(allwords, strings.Join(tempwords, " "))
				}
				break
			}
		}
		if len(allwords) == 0 {
			nf2.Write(tit)
			nf2.Write(U1("\n"))
		} else {
			nf2.Write(U1(strings.Join(allwords, "\n")))
			nf2.Write(U1("\n"))
		}
	}
	nf2.Close()
	nf.Close()

}

// is integer
func isi(numberdata any) bool {
	switch v := numberdata.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case string:
		return dmr.MatchString(v)
	default:
		E("格式错误", tn(v), v)
	}
	return false
}

// hex to int8
func hd1(src any) int8 {
	switch v := src.(type) {
	case string:
		rl, rle := strconv.ParseInt(v, 16, 64)
		if rle == nil {
			return i1(rl)
		}
	default:
		E("类型错误", tn(src), src)
	}
	return -1
}

// hex to int16
func hd2(src any) int16 {
	switch v := src.(type) {
	case string:
		rl, rle := strconv.ParseInt(v, 16, 64)
		if rle == nil {
			return i2(rl)
		}
	default:
		E("类型错误", tn(src), src)
	}
	return -1
}

// hex to int32
func hd4(src any) int32 {
	switch v := src.(type) {
	case string:
		rl, rle := strconv.ParseInt(v, 16, 64)
		if rle == nil {
			return i4(rl)
		}
	default:
		E("类型错误", tn(src), src)
	}
	return -1
}

// hex to int64
func hd(src any) int64 {
	switch v := src.(type) {
	case string:
		rl, rle := strconv.ParseInt(v, 16, 64)
		if rle == nil {
			return i8(rl)
		}
	default:
		E("类型错误", tn(src), src)
	}
	return -1
}

// hex to int8
func huu(src any) uint8 {
	switch v := src.(type) {
	case string:
		rl, rle := strconv.ParseUint(v, 16, 64)
		if rle == nil {
			return u1(rl)
		}
	default:
		E("类型错误", tn(src), src)
	}
	return ^uint8(0)
}

// hex to int64
func hu(src any) uint64 {
	switch v := src.(type) {
	case string:
		rl, rle := strconv.ParseUint(v, 16, 64)
		if rle == nil {
			return u8(rl)
		}
	default:
		E("类型错误", tn(src), src)
	}
	return ^uint64(0)
}

func newf(path string) (out *os.File) {
	nf, nfe := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0666)
	if nfe == nil {
		return nf
	}
	return nil
}

// bytes join to bytes
func zj(vs ...any) (out []byte) {
	for _, v := range vs {
		switch r := v.(type) {
		case []byte:
			out = append(out, r...)
		case string:
			out = append(out, U1(r)...)
		default:
			E("error type", tn(r), r)
		}
	}
	return out
}

func cu(b byte) (out byte) {
	if b >= 'a' && b <= 'z' {
		return b - 32
	}
	return b
}

func cl(b byte) (out byte) {
	if b >= 'A' && b <= 'Z' {
		return b + 32
	}
	return b
}

// capitalize word return bytes
func capz(en any) (out []byte) {
	switch v := en.(type) {
	case string:
		enz := []byte(v)
		enz[0] = cu(enz[0])
		return []byte(enz)
	case []byte:
		v[0] = cu(v[0])
		return []byte(v)
	case []rune:
		enz := []byte(s(v))
		enz[0] = cu(enz[0])
		return []byte(enz)
	default:
		E("type error", tn(en), en)
	}
	return nil
}

// rand integer
func rdi(n ...int) int {
	if len(n) > 0 {
		return rand.Intn(n[0])
	} else {
		return rand.Int()
	}
}

// capitalize word return string
func caps(en any) (out string) {
	switch v := en.(type) {
	case string:
		enz := []byte(v)
		enz[0] = cu(enz[0])
		return s(enz)
	case []byte:
		v[0] = cu(v[0])
		return s(v)
	case []rune:
		enz := []byte(s(v))
		enz[0] = cu(enz[0])
		return s(enz)
	default:
		E("type error", tn(en), en)
	}
	return ""
}

func fis(path string) (str string) {
	ctt, _ := ioutil.ReadFile(path)
	return string(ctt)
}

// file to text line
func fili(path string) (li []string) {
	return rss("\n", str(fis(path), "\r\n"))
}

func sR(src []byte) (out []rune) {
	return []rune(s(src))
}

func precnt(a any, ch rune) (n int) {
	switch v := a.(type) {
	case string:
		for _, c := range []rune(v) {
			if c == ch {
				n += 1
			}
		}
		return n
	case []rune:
		for _, c := range v {
			if c == ch {
				n += 1
			}
		}
		return n
	case []byte:
		for _, c := range sR(v) {
			if c == ch {
				n += 1
			}
		}
		return n
	default:
		E("type error", tn(a), a)
	}
	return -1
}

// string join
func sj(sep string, slist ...string) (out string) {
	return strings.Join(slist, sep)
}

// 有没有一种结构算法支持map算法又支持tree算法, 带关系的map就是maptree.
type Task struct {
}

// MapTree类型
type LangName struct {
	Name         string
	Sub          []*LangName
	time_sub     *amap[int64, *LangName]
	time_task    *amap[int64, *LangName]
	trigger_task map[string]*LangName
}

var lnr *LangName //lang name root
func NameTextLangName(name, text string) (out *LangName) {

	return out
}
func (ln *LangName) LoadLangPath(path string) {
}
func (ln *LangName) LoadLangText(text string) {
}
func (ln *LangName) Calculate(LangNameText string) (out any) {
	return nil
}
func (ln *LangName) SimulateCalculate(langname *LangName) {
}
func (ln *LangName) ParseLangText(LangNameText string) (out *LangName) {
	return nil
}
func (ln *LangName) UnderstandNameText(name, text string) (out *LangName) {
	return nil
}
func (ln *LangName) HasCategoryTop(catapath []string) (out bool) {
	return false
}
func (ln *LangName) Category() (catapath []string) {
	return nil
}
func (ln *LangName) Unload() {
}

// 获取目录下面所有名字
func DirGetNameSet(dirpath string, namesmap ...map[string]bool) (out map[string]bool) {
	if namesmap == nil {
		namesmap = append(namesmap, make(map[string]bool))
	}
	sub, sube := os.ReadDir(dirpath)
	if sube == nil {
		for _, su := range sub {
			if su.Name() == "." || su.Name() == ".." {
				continue
			}
			namesmap[0][su.Name()] = true
			if su.IsDir() {
				DirGetNameSet(dirpath+"/"+su.Name(), namesmap...)
			}
		}
	}
	return namesmap[0]
}

//input time
func intm(input string) (tm time.Time) {
	if input == "now" {
		tm = time.Now()
	} else if len(input) > 0 && input[0] == '-' && input[len(input)-1] == 'd' { //day
		tm = time.Now().Add(sdur(input) * 24 * 3600 * time.Second)
	} else if len(input) > 0 && input[0] == '-' && input[len(input)-1] == 'h' { //hour
		tm = time.Now().Add(sdur(input) * 3600 * time.Second)
	} else if len(input) > 0 && input[0] == '-' && input[len(input)-1] == 'm' { //minute
		tm = time.Now().Add(sdur(input) * 60 * time.Second)
	} else if len(input) > 0 && input[0] == '-' && input[len(input)-1] == 'M' { //month
		tm = time.Now().Add(sdur(input) * 30 * 24 * time.Hour)
	} else if len(input) > 0 && input[0] == '-' && input[len(input)-1] == 's' {
		tm = time.Now().Add(sdur(input) * time.Second)
	} else {
		tm = iotm(input)
	}
	return tm
}

// ISO time to time.Time 2024-12-22T22:22:22
func iotm(str string) time.Time {
	if len(str)==0 {
		return tmzero()
	}
	if strings.Index(str, ":") == strings.LastIndex(str, ":") {
		tim, tie := time.ParseInLocation("2006-01-02T15:04", str, time.Local)
		if tie == nil {
			return tim
		}
		return tim
	}
	tim, tie := time.ParseInLocation("2006-01-02T15:04:05", str, time.Local)
	if tie == nil {
		return tim
	}
	return tim
}

func tmio(t time.Time) (out string) {
	return t.Format("2006-01-02T15:04:05.999999999")
}

//input time rage
func intmrg(tm string)  (min,max time.Time) {
	tmrg:=rss(",",tm)
	if len(tmrg)==2 {
		if len(tmrg[0])==0 {
			return tmzero(), intm(tmrg[1])
		} else if len(tmrg[1])==0 {
			return intm(tmrg[0]),tmmax()
		}else{
			return intm(tmrg[0]),intm(tmrg[1])
		}
	}else if len(tmrg[0])>0 {//一个就是开始时间
		return intm(tmrg[0]), tmmax()
	}else{
		return tmzero(),tmmax()
	}
}

//input size range
func insi(sizerange string)  (min,max int64) {
	tmrg:=rss(",",sizerange)
	if len(tmrg)==2 {
		if len(tmrg[0])==0 {
			return 0, si8(tmrg[1])
		} else if len(tmrg[1])==0 {
			return si8(tmrg[0]),i8max
		}else{
			return si8(tmrg[0]),si8(tmrg[1])
		}
	}else if len(tmrg[0])>0 {//大小一样
		return si8(tmrg[0]), si8(tmrg[0])
	}else{
		return 0,i8max
	}
}