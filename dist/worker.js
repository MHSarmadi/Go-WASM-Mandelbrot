importScripts("wasm_exec.js")

const go = new Go();
let ready = false;

WebAssembly.instantiateStreaming(fetch("main.wasm"), go.importObject)
	.then(result => {
		go.run(result.instance)
		ready = true
		postMessage({ type: "READY" })
	})
	.catch(err => console.error(err))

onmessage = function(e) {
	if (!ready) {
		postMessage({ type: "ERROR", payload: "WASM not ready" })
		return
	}
	const { real_min, imag_min, real_max, imag_max, real_dots, imag_dots } = e.data
	const result = mandelbrot(real_min, imag_min, real_max, imag_max, real_dots, imag_dots)
	
	postMessage({ type: "RESULT", payload: result })
}