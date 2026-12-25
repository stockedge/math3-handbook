package universal

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"
	"testing"
)

func TestPrint(t *testing.T) {
	word := func(a, b int) []int { return append(make([]int, a), slices.Repeat([]int{1}, b)...) }
	lg := func(r *big.Rat) float64 { a, b := new(big.Float).SetInt(r.Num()), new(big.Float).SetInt(r.Denom()); ea, eb := new(big.Float), new(big.Float); x, y := a.MantExp(ea), b.MantExp(eb); fa, _ := ea.Float64(); fb, _ := eb.Float64(); return math.Log2(fa) + float64(x) - math.Log2(fb) - float64(y) }
	for _, n := range []int{100, 1000, 10000, 100000} {
		h, o := Regret(n-n/10, n/10)
		nh := float64(n) * (-0.1*math.Log2(0.1) - 0.9*math.Log2(0.9))
		fmt.Printf("n %d nh %.3f one %.3f kt %.3f extra %.3f half log %.3f\n", n, nh, nh+o, nh+h, h, math.Log2(float64(n))/2)
	}
	fmt.Println("P(8,2)", Estimate(word(8, 2)), lg(Estimate(word(8, 2))), lg(Estimate(word(900, 100))), Cost(word(900, 100), 2, 0, 0.5))
	for s := uint64(1); s <= 3; s++ {
		x, y := Coin(s, 1000000, 0.1), Chain(s, 1000000)
		for _, n := range []int{1000, 10000, 100000, 1000000} {
			f := float64(n)
			fmt.Printf("seed %d n %d | coin ones %d phrases %d LZ %.4f KT0 %.4f KT1 %.4f KT3 %.4f | chain LZ %.4f phrases %d KT0 %.4f KT1 %.4f KT2 %.4f KT3 %.4f\n", s, n, len(Returns(x[:n], 1))+1, len(Parse(x[:n])), float64(CodeLength(Parse(x[:n]), 2))/f, Cost(x[:n], 2, 0, .5)/f, Cost(x[:n], 2, 1, .5)/f, Cost(x[:n], 2, 3, .5)/f,
				float64(CodeLength(Parse(y[:n]), 2))/f, len(Parse(y[:n])), Cost(y[:n], 2, 0, .5)/f, Cost(y[:n], 2, 1, .5)/f, Cost(y[:n], 2, 2, .5)/f, Cost(y[:n], 2, 3, .5)/f)
		}
		r := Returns(y, 1)
		sum := 0
		for _, v := range r { sum += v }
		slices.Sort(r)
		fmt.Println("returns to 1 in the chain", len(r), float64(sum)/float64(len(r)), "ones share", float64(len(r)+1)/1e6, r[len(r)-1])
	}
	var num, dec, tab strings.Builder
	for i := 1; i <= 20000; i++ { fmt.Fprintf(&dec, "%d\n", i) }
	for i := 1; i <= 100; i++ { for j := 1; j <= 100; j++ { fmt.Fprintf(&tab, "%d x %d = %d\n", i, j, i*j) } }
	for i := 1; i < 65536; i++ { fmt.Fprintf(&num, "%b", i) }
	var ch strings.Builder
	for _, a := range Chain(1, 100000) { fmt.Fprintf(&ch, "%d", a) }
	z := toInts(num.String(), '0')
	fmt.Println("numbers", len(z), len(Parse(z)), CodeLength(Parse(z), 2))
	zz := make([]int, 1000000)
	fmt.Println("zeros", len(Parse(zz)), CodeLength(Parse(zz), 2), Parse(zz)[1413])
	fmt.Println(Parse(toInts("1011010100010", '0')), len(Encode(toInts("1011010100010", '0'), 2)))
	for i, s := range []string{dec.String(), ch.String(), tab.String()} {
		x := toInts(s, 0)
		x2, rd := Decode(Encode(x, 256), len(x), 256)
		fmt.Printf("file %d bytes %d phrases %d LZ %.3f ok %v %v |", i, len(x), len(Parse(x)), float64(CodeLength(Parse(x), 256))/float64(len(x)), slices.Equal(x, x2), rd)
		for k := 0; k <= 3; k++ { fmt.Printf(" %.3f/%.3f", Cost(x, 256, k, .5)/float64(len(x)), Cost(x, 256, k, 1.0/32)/float64(len(x))) }
		fmt.Println()
	}
	for _, k := range []int{1, 2, 3, 1000, 1000000} { fmt.Println(k, Integer(k), len(Integer(k)), math.Log2(float64(k))+2*math.Log2(1+math.Log2(float64(k)))+1) }
	// pointers into the past
	for _, n := range []int{2, 4, 8, 12, 16} {
		x := Coin(1, 1000000, 0.1)
		cnt, sum, none, bitsum := 0, 0.0, 0, 0
		for at := 100000; at+n <= 1000000 && cnt < 2000; at += 449 {
			r := Back(x[at-100000:at+n], 100000, n)
			cnt++
			if r == 0 { none++; continue }
			sum += math.Log2(float64(r)); bitsum += len(Integer(r))
		}
		fmt.Printf("back n %d none %d/%d mean log R/n %.4f code/n %.4f\n", n, none, cnt, sum/float64(cnt-none)/float64(n), float64(bitsum)/float64(cnt-none)/float64(n))
	}
	x := Coin(1, 60, 0.3)
	fmt.Println(x, Cost(x, 2, 0, .5))
}

func toInts(s string, zero rune) []int {
	x := []int{}
	for _, r := range s { x = append(x, int(r-zero)) }
	return x
}
