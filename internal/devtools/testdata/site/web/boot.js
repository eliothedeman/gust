(async () => {
	const go = new Go();
	const source = await fetch("./main.wasm");
	const { instance } = await WebAssembly.instantiateStreaming(source, go.importObject);
	go.run(instance);
})();
