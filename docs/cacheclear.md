# Cache Clear

To enqueue a clear operation you need to send a CacheClear object. The `FQDN` attribute in the object must be a subdomain of the domain mentioned in the call.

```go
type CacheClear struct {
    FQDN      string   `json:"fqdn,omitempty"`
    Resource  string   `json:"resource"`
    Bulk      []string `json:"bulk,omitempty"`
    Recursive bool     `json:"recursive"`
}
```
| Field | Type | Description|
|---|---|---|
| `FQDN` | string | A specific SubdomainName. |
| `Resource` | string | A specific path to be cache-cleared. Wildcards can be used. (The path is relative to the root of the website).|
| `Bulk` | []string | Up to 50 paths or patterns to clear with one request. When it is set, `Resource` is ignored. See [Clear several paths with one request](#clear-several-paths-with-one-request). |
| `Recursive` | bool |  A boolean value to define if the cache purge should be done recursively. |



## Clear the cache of a subdomain
To enqueue a cache clear operation for all `*.jpg` resources in `www.example.com` you can do the following call:

### Example
```go
domainId := 123
cc := &myrasec.CacheClear{
    FQDN: "www.example.com",
    Resource: "/*.jpg",
    Recursive: true,
}
cc, err := api.ClearCacheContext(ctx, cc, domainId)
if err != nil {
    panic(err)
}

log.Println(cc)
```

## Clear the cache of a complete domain
To enqueue a cache clear operation for the complete domain you can create the `myrasec.ClearCache` struct without the `FQDN`
```go
domainId := 123
cc := &myrasec.CacheClear{
    Resource: "/*.jpg",
    Recursive: true,
}
result, err := api.ClearCacheContext(ctx, cc, domainId)
if err != nil {
    panic(err)
}

log.Println(result)
```

## Clear several paths with one request
`Bulk` takes up to 50 paths or patterns. When it is set, the API clears these and ignores `Resource`. `FQDN` and `Recursive` apply to every entry.

### Example
```go
domainId := 123
cc := &myrasec.CacheClear{
    FQDN:      "www.example.com",
    Bulk:      []string{"/index.html", "/assets/*.css", "/assets/*.js"},
    Recursive: true,
}
result, err := api.ClearCacheContext(ctx, cc, domainId)
if err != nil {
    panic(err)
}

log.Println(result)
```

What to know about `Bulk`:

- The API refuses more than 50 entries and an entry that is not a text, with a violation at `bulk`.
- The API does not check an entry for the characters it refuses in `Resource` (a colon, a tab or a line break). It accepts such an entry and fails to clear it.
- An empty entry is read as `/*`, like an empty `Resource`.
- The API does not report a result per entry. The returned objects name the last path.
- With `FQDN` the last entry decides whether the call fails. When an earlier entry failed and the last one was cleared, the call returns no error.
- Without `FQDN` one failed entry makes the call fail, although the other entries were cleared.
- Send one request per path when the result of every path matters.


## Resource Pattern matching
Internally we use the [fnmatch](https://man7.org/linux/man-pages/man3/fnmatch.3.html) (flags=FNM_PATHNAME) function to find the matching resources that should be deleted. To allow you to do recursive deletion in folder, the flag `recursive` was added.

| Pattern | Recursive | Resource | Result |
|---|---|---|---|
| `/*.js` | No | `/main.js` | **match** |
| `/*.js` | No | `/folder/main.js` | **no match** |
| `/*.js` | No | `/testmain.js` | **no match** |
| `.js` | Yes | `/assets/script.js` | **match** |
| `.js` | Yes | `/assets/jquery/jquery.js` | **match** |
| `.js` | Yes | `/main.js` | **match** |
| `.js` | Yes | `/main.css` | **no match** |
| `.js` | Yes | `/assets/js/source.map` | **no match** |
| `/assets/*.js` | No | `/assets/script.js` | **match** |
| `/assets/*.js` | No | `/asset/script.js` | **no match** |
| `/assets/*.js` | No | `/main.js` | **no match** |
| `/assets/*.js` | No | `/folder/js/script.js` | **no match** |
| `/assets/*.js` | Yes | `/assets/script.js` | **match** |
| `/assets/*.js` | Yes | `/assets/jquery/jquery.js` | **match** |
| `/assets/*.js` | Yes | `/main.js` | **no match** |
| `/assets/*.js` | Yes | `/js/angular.js` | **no match** |
| `/*.*` | Yes | `/main.js` | **match** |
| `/*` | Yes | `/main.js` | **match** |
