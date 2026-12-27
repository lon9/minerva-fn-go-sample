# minerva-fn-go-sample

Minimal Functions Framework (Go) HTTP function used to verify minerva DeployFunction end to end. Entry point: `Hello`.

Call it with `?name=Aki` to get `hello Aki`. A request with no `name`, or an empty one, gets `400` with `name is required`.
