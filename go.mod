module github.com/georgewfraser/hobbes

require (
	cloud.google.com/go v0.37.2
	github.com/Azure/golua v0.0.0-20190201163710-5105380e8196
	github.com/Pallinder/go-randomdata v1.1.0
	github.com/bunnylang/gofork v0.0.0-20180825202805-3f64bb9750d2
	github.com/google/btree v0.0.0-20180813153112-4030bb1f1f0c
)

// Bug fixes https://github.com/georgewfraser/golua
replace github.com/Azure/golua => ../golua

go 1.13
