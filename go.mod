module github.com/georgewfraser/hobbes

require (
	github.com/Azure/golua v0.0.0-20190201163710-5105380e8196
	github.com/bunnylang/gofork v0.0.0-20180825202805-3f64bb9750d2
	github.com/google/btree v0.0.0-20180813153112-4030bb1f1f0c
)

// Bug fixes https://github.com/georgewfraser/golua
replace github.com/Azure/golua => ../golua
