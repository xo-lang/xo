// Command rsa is std/crypto's RSA decryption reference program (decision
// 0764 stage F; was internal/stdtest/rsafuzz_test.go, decision 0618):
// each `ID KIND HEX` line in, Go's crypto/rsa answer out as `ID ANSWER`,
// the answer the hex of its text. The key is KEY, the 2048-bit PKCS #8
// key std/native/crypto_test.xo's RSA property test holds as RSA_KEY (the
// two must match). Kinds: oaep, the input the hash name (Sha1, Sha256 or
// Sha512), NUL, the label, NUL, the ciphertext, Go's DecryptOAEP; and
// pkcs1v15, the input the ciphertext, Go's DecryptPKCS1v15. The answer is
// "ok:HEX" of the message or "err:TEXT".
package main

import (
	"bufio"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"hash"
	"os"
	"strings"
)

// KEY is the test's key (generated once with rsa.GenerateKey, 2026-11-24).
const KEY = "308204bd020100300d06092a864886f70d0101010500048204a7308204a30201000282010100b42fe5c6b8cac45f77e67ffb9d2632d0527c25b4fbab468750a2b833cf2ebeab017be4279bd3944863d54ee647bd8bd714cf2fcc85423af86d5260f3ddf14a02be5a03188c6e176a316c1aa3c4ffb83ef1d3782e0bc29db3cdf2d4061353af2119cd06c73ba264222ee062555c89f5b8ba96340b1f407488725391e7d19c6153b83762a4b8a924f63733bd3f2b525c03e41e6ca695497ec4dfa9c5dc095a46cc13840de30468331a8fa069802ff2cee78e6118ee6f1a4d3c4b7d3606281133f666e6e4b2c4ba2d70e144c5859a671f60d37ccdb17bc5116e7b6e1b84d8b46967f33ee017f0bd87d952544e11ef93e9845032835bbc9198ebbfd11a8dfb45700d02030100010282010014a8b135999655f18433bf54bfedd341a3536c97558b8ba8940c34066ca8b55fb1e9dc7cd616ea176aaad842fad2b6a7d050f8f0000f59e785d13e2077bfe4767010adee309ba6bf9c2f02d6e80d51b895cd6328145d19ebb59f33c4068f3fb311dc39fcb9cfa29f70b47551c82c6129eeeaadc8e0aa693203b9a52ee90f7ef1031bea9de16a13c19a86fd827215e55e707090d4940a70b39b521ab1d93914577297ae273b625c0b8003e0a6520ed4a8c33e35fb13cf275a5a65c3023cbb71307488be52aa6d86ead8d3964a6566c61d3514985098e1339c367f559f1b4fba11dd4682da67db977729bb025267b49e56b0334f0decbb753cff893656b3f2a59902818100d590f941749a69e1b22b84e8e08e02e23336be5d4d5c6c48cfbdc61868e39c5151b4ce78d80800a09cc33bb9412674a9b4c7dbfd7923f2c9846775f9e6ad7652795ba29406771a4f2332a3bbb67411e82206fc3ed5a1251016af255dd148a8dae09620e5948c314d6e29cd76e9622ab4e340313982973a9815a85418c7fe1e5702818100d7fd182c23d43a2bd04e55968fb665ee2f2219e85b6116a3b7f6b24a8bb7af927012686753c638ae8ce1617cfa34daa15642ba34b2d649c55f0835eddfc1b531cdc009842d641398962055c7958c965d42ac13e94ea7f5ff10106257c8fa0c677b71e3e48547ea50b4994b9cee60f6e9a4124dbb1211bdc6512975fceca3de3b0281803c115f9a0272dfef040eeb7e1892b8cae87eb0424bdcfff3e6c248b25ae611f46957c26f08cc0f691d4e6840edcb242b0b56df5046bf4ead51594c3c729e3d566b1dd3f7706e156f46c61a79549306ea548fc468e3eb4422674ef1e29657aa6e8d968c40266cdbfd1c4c13a72b7359f1b0ad406b1d88ed8913265a28f22f4e57028181008ff8b8352c08da61bc2f8b239a5625e9b7e74e47b129ad72a23cc229a8aa5f51087d6cb47b8624e04d2e2ad2a8e1b45e58e68fc272f71e237f2e34ec83fb563185899d8e4ac76bbc894db28020729f04395e04c3bed77cc5714aca92e377b1ef04bd2d0075cb33286ac9c83a2a37de3e6d4c7a1dd97494006eb7695b97cdbf630281804207eaded02d82d84208d5553d12601652691e510217a8f06ced65d495c6cba8d16c959260d761ed930fb5ee3eb071efc97d41a0467af469ae6f6689b123c3c10d4d5e386ff1c94aadca1cb1a4444e1ca5fc4a88e1bb4eb6f8cc6e8361f6b9750014c55d62e5b9f808294e720fe2754b3835d4e9b77c312147963a63cfe1544b"

func answer(k *rsa.PrivateKey, kind, in string) (string, bool) {
	var m []byte
	var err error
	switch kind {
	case "oaep":
		f := strings.SplitN(in, "\x00", 3)
		if len(f) != 3 {
			return "", false
		}
		var h hash.Hash
		switch f[0] {
		case "Sha1":
			h = sha1.New()
		case "Sha256":
			h = sha256.New()
		case "Sha512":
			h = sha512.New()
		default:
			return "", false
		}
		m, err = rsa.DecryptOAEP(h, nil, k, []byte(f[2]), []byte(f[1]))
	case "pkcs1v15":
		m, err = rsa.DecryptPKCS1v15(nil, k, []byte(in))
	default:
		return "", false
	}
	if err != nil {
		return "err:" + err.Error(), true
	}
	return "ok:" + hex.EncodeToString(m), true
}

func main() {
	der, err := hex.DecodeString(KEY)
	if err != nil {
		panic(err)
	}
	pk, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		panic(err)
	}
	k := pk.(*rsa.PrivateKey)
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := answer(k, f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "rsa: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
