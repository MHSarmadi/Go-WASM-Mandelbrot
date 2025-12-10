package main

import (
	"math/cmplx"
	"sync"
	"syscall/js"
)

const THRESHOLD float64 = 2
const MAX_ITERS uint = 256

func calc_mandel_for_one_point(point complex128) uint {
	z := complex128(0)
	for i := range MAX_ITERS {
		z = z*z + point

		if cmplx.Abs(z) > THRESHOLD {
			return uint(i)
		}
	}
	return MAX_ITERS
}

func calc_mandel_for_range(min, max complex128, real_dots, imag_dots uint) (values [][]uint) {
	values = make([][]uint, real_dots)
	for i := range values {
		values[i] = make([]uint, imag_dots)
	}

	real_spacing := (real(max) - real(min)) / float64(real_dots)
	imag_spacing := (imag(max) - imag(min)) / float64(imag_dots)

	var wg sync.WaitGroup
	wg.Add(int(real_dots))

	for real_i := range real_dots {
		go func(real_i uint) {
			defer wg.Done()
			for imag_i := range imag_dots {
				point := min + complex(float64(real_i)*real_spacing, float64(imag_i)*imag_spacing)
				values[real_i][imag_i] = calc_mandel_for_one_point(point)
			}
		}(real_i)
	}

	wg.Wait()
	return
}

func main() {
	js.Global().Set("mandelbrot", js.FuncOf(func(this js.Value, args []js.Value) any {
		min := complex(args[0].Float(), args[1].Float())
		max := complex(args[2].Float(), args[3].Float())

		real_dots := uint(args[4].Int())
		imag_dots := uint(args[5].Int())

		mandel := calc_mandel_for_range(min, max, real_dots, imag_dots)
		println("Done. returning.")

		JS_ARR := js.Global().Get("Array")

		js_arr := JS_ARR.New(len(mandel))
		for i := range mandel {
			row := JS_ARR.New(len(mandel[i]))
			for j := range mandel[i] {
				row.SetIndex(j, mandel[i][j])
			}
			js_arr.SetIndex(i, row)
		}
		js_arr.Set("MAX_ITERS", js.ValueOf(MAX_ITERS))
		return js_arr
	}))

	select {}
}
