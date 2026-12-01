# Tag settings

For tag settings you need the object from [Tag](./tag.md) and [Settings](./subdomain_settings.md)

## Create/Update/Delete
To create/update/delete a tag settings you need to send a `map[string]interface{}` with a tagId.

To create/update you add the specific attribute to the map with the required value.

To delete an attribute you have to add the attribute with `nil`.

Only attributes in the map will be touched in the api.

The result is a `*map[string]any`. When every attribute in the map was set to `nil`, it is an empty map.
### Example
```go
tagId := 0000
settingsMap['only_https'] = true // update/create
settingsMap['myra_ssl_header'] = nil // delete
ts, err := api.UpdateTagSettingsPartialContext(ctx, settingsMap, tagId)
if err != nil {
    log.Fatal(err)
}
```

## Read
To list all tag settings you need to send a tagId.

### Example
```go
tagId := 0000
ts, err := api.ListTagSettingsContext(ctx, tagId)
if err != nil {
    log.Fatal(err)
}
```

## Private key settings

See [Private key settings](./subdomain_settings.md#private-key-settings) for API rollout requirements, the single-element marker contract and the difference between inheritance and an empty override. For tags, use `UpdateTagSettingsPartialContext` to send an explicit `nil` or `[]string{}`.

## CSP nonce settings

See [CSP nonce settings](./subdomain_settings.md#csp-nonce-settings) for the meaning of `csp_nonce` and `csp_nonce_psk`, the PSK format and the write semantics. For tags, use `UpdateTagSettingsPartialContext` with `nil` to go back to inherit. The API refuses to delete a settings tag with CSP nonce settings, or to assign it to or remove it from a subdomain, when a subdomain would then have the replacement on without a PSK or together with Caching 3.x (Brotli).
