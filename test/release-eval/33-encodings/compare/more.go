package main

func more(o *out, kind string, in []byte) {
	switch kind {
	case "mp":
		mpCase(o, in)
	case "cbor":
		cborCase(o, in)
	case "toml":
		tomlCase(o, in)
	case "xml":
		xmlCase(o, in)
	default:
		panic("unknown kind " + kind)
	}
}
