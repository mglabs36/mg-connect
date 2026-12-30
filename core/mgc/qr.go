package mgc

import "errors"

// Küçük QR kodlayıcı: bayt kipi, M düzeyi hata düzeltme, sürüm 1-15 (ISO/IEC 18004).

var qrBlocks = [16][5]int{ // {blok başına düzeltme, grup1 blok, grup1 veri, grup2 blok, grup2 veri}
	{}, {10, 1, 16, 0, 0}, {16, 1, 28, 0, 0}, {26, 1, 44, 0, 0}, {18, 2, 32, 0, 0}, {24, 2, 43, 0, 0}, {16, 4, 27, 0, 0}, {18, 4, 31, 0, 0},
	{22, 2, 38, 2, 39}, {22, 3, 36, 2, 37}, {26, 4, 43, 1, 44}, {30, 1, 50, 4, 51}, {22, 6, 36, 2, 37}, {22, 8, 37, 1, 38}, {24, 4, 40, 5, 41}, {24, 5, 41, 5, 42}}

var qrAlign = [16][]int{nil, {}, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}, {6, 30, 54}, {6, 32, 58}, {6, 34, 62}, {6, 26, 46, 66}, {6, 26, 48, 70}}

var gfExp [512]byte
var gfLog [256]byte

func init() {
	x := 1
	for i := 0; i < 255; i++ {
		gfExp[i], gfExp[i+255] = byte(x), byte(x)
		gfLog[x] = byte(i)
		if x <<= 1; x > 255 {
			x ^= 0x11d
		}
	}
}

func rs(data []byte, n int) []byte {
	g := make([]byte, n) // baştaki 1 yazılmaz
	g[n-1] = 1
	root := byte(1)
	mul := func(a, b byte) byte {
		if a == 0 || b == 0 {
			return 0
		}
		return gfExp[int(gfLog[a])+int(gfLog[b])]
	}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			g[j] = mul(g[j], root)
			if j+1 < n {
				g[j] ^= g[j+1]
			}
		}
		root = mul(root, 2)
	}
	r := make([]byte, n)
	for _, b := range data {
		f := b ^ r[0]
		copy(r, r[1:])
		r[n-1] = 0
		for i := range r {
			r[i] ^= mul(g[i], f)
		}
	}
	return r
}

func qrEncode(data []byte) ([][]bool, error) {
	v, capacity := 0, 0
	for i := 1; i <= 15; i++ {
		b := qrBlocks[i]
		capacity = b[1]*b[2] + b[3]*b[4]
		head := 12
		if i >= 10 {
			head = 20
		}
		if len(data)*8+head <= capacity*8 {
			v = i
			break
		}
	}
	if v == 0 {
		return nil, errors.New("QR verisi çok uzun")
	}
	var bits []bool
	put := func(x, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, x>>i&1 == 1)
		}
	}
	put(4, 4)
	if v < 10 {
		put(len(data), 8)
	} else {
		put(len(data), 16)
	}
	for _, b := range data {
		put(int(b), 8)
	}
	put(0, min(4, capacity*8-len(bits)))
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	for p := 0; len(bits) < capacity*8; p++ {
		put([]int{0xec, 0x11}[p%2], 8)
	}
	cw := make([]byte, capacity)
	for i, b := range bits {
		if b {
			cw[i/8] |= 0x80 >> (i % 8)
		}
	}
	b := qrBlocks[v]
	var blocks, ecc [][]byte
	for i, off := 0, 0; i < b[1]+b[3]; i++ {
		n := b[2]
		if i >= b[1] {
			n = b[4]
		}
		blocks = append(blocks, cw[off:off+n])
		ecc = append(ecc, rs(cw[off:off+n], b[0]))
		off += n
	}
	var out []byte
	for i := 0; i < max(b[2], b[4]); i++ {
		for _, x := range blocks {
			if i < len(x) {
				out = append(out, x[i])
			}
		}
	}
	for i := 0; i < b[0]; i++ {
		for _, x := range ecc {
			out = append(out, x[i])
		}
	}
	n := 17 + 4*v
	m, fn := make([][]bool, n), make([][]bool, n)
	for i := range m {
		m[i], fn[i] = make([]bool, n), make([]bool, n)
	}
	set := func(x, y int, d bool) {
		if x >= 0 && y >= 0 && x < n && y < n {
			m[y][x], fn[y][x] = d, true
		}
	}
	for i := 0; i < n; i++ {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	abs := func(a int) int { return max(a, -a) }
	for _, p := range [][2]int{{3, 3}, {n - 4, 3}, {3, n - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d := max(abs(dx), abs(dy))
				set(p[0]+dx, p[1]+dy, d != 2 && d != 4)
			}
		}
	}
	al := qrAlign[v]
	for i, ay := range al {
		for j, ax := range al {
			if i == 0 && j == 0 || i == 0 && j == len(al)-1 || i == len(al)-1 && j == 0 {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(ax+dx, ay+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	format := func(mask int) {
		d := mask // M düzeyi: 00
		r := d
		for i := 0; i < 10; i++ {
			r = r<<1 ^ (r>>9)*0x537
		}
		f := (d<<10 | r) ^ 0x5412
		g := func(i int) bool { return f>>i&1 == 1 }
		for i := 0; i <= 5; i++ {
			set(8, i, g(i))
		}
		set(8, 7, g(6))
		set(8, 8, g(7))
		set(7, 8, g(8))
		for i := 9; i < 15; i++ {
			set(14-i, 8, g(i))
		}
		for i := 0; i < 8; i++ {
			set(n-1-i, 8, g(i))
		}
		for i := 8; i < 15; i++ {
			set(8, n-15+i, g(i))
		}
		set(8, n-8, true)
	}
	format(0)
	if v >= 7 {
		r := v
		for i := 0; i < 12; i++ {
			r = r<<1 ^ (r>>11)*0x1f25
		}
		x := v<<12 | r
		for i := 0; i < 18; i++ {
			b := x>>i&1 == 1
			set(n-11+i%3, i/3, b)
			set(i/3, n-11+i%3, b)
		}
	}
	i := 0
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < n; vert++ {
			for j := 0; j < 2; j++ {
				x, y := right-j, vert
				if (right+1)&2 == 0 {
					y = n - 1 - vert
				}
				if !fn[y][x] && i < len(out)*8 {
					m[y][x] = out[i/8]>>(7-i%8)&1 == 1
					i++
				}
			}
		}
	}
	masks := []func(x, y int) bool{
		func(x, y int) bool { return (x+y)%2 == 0 }, func(x, y int) bool { return y%2 == 0 },
		func(x, y int) bool { return x%3 == 0 }, func(x, y int) bool { return (x+y)%3 == 0 },
		func(x, y int) bool { return (x/3+y/2)%2 == 0 }, func(x, y int) bool { return x*y%2+x*y%3 == 0 },
		func(x, y int) bool { return (x*y%2+x*y%3)%2 == 0 }, func(x, y int) bool { return ((x+y)%2+x*y%3)%2 == 0 }}
	apply := func(k int) {
		for y := range m {
			for x := range m {
				if !fn[y][x] && masks[k](x, y) {
					m[y][x] = !m[y][x]
				}
			}
		}
	}
	best, bestP := 0, 1<<30
	for k := range masks {
		apply(k)
		format(k)
		if p := qrPenalty(m); p < bestP {
			best, bestP = k, p
		}
		apply(k)
	}
	apply(best)
	format(best)
	return m, nil
}

func qrPenalty(m [][]bool) int {
	n, p, dark := len(m), 0, 0
	for _, t := range []bool{false, true} {
		at := func(a, b int) bool {
			if t {
				return m[b][a]
			}
			return m[a][b]
		}
		for a := 0; a < n; a++ {
			run := 1
			for b := 1; b < n; b++ {
				if at(a, b) == at(a, b-1) {
					if run++; run == 5 {
						p += 3
					} else if run > 5 {
						p++
					}
				} else {
					run = 1
				}
			}
			for b := 0; b+11 <= n; b++ {
				x := 0
				for i := 0; i < 11; i++ {
					x <<= 1
					if at(a, b+i) {
						x |= 1
					}
				}
				if x == 0x5d0 || x == 0x05d {
					p += 40
				}
			}
		}
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if m[y][x] {
				dark++
			}
			if x+1 < n && y+1 < n && m[y][x] == m[y][x+1] && m[y][x] == m[y+1][x] && m[y][x] == m[y+1][x+1] {
				p += 3
			}
		}
	}
	d := dark*20 - n*n*10
	return p + max(d, -d)/(n*n)*10
}

func qrRows(m [][]bool) []string {
	r := make([]string, len(m))
	for i, row := range m {
		b := make([]byte, len(row))
		for j, d := range row {
			b[j] = '0'
			if d {
				b[j] = '1'
			}
		}
		r[i] = string(b)
	}
	return r
}
