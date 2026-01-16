package key

type Key interface {
	Raw() Raw
}

type Raw interface {
	Bytes() []byte
	String() string
	GoString() string
}
