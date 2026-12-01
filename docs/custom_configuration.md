# Custom configuration

A custom configuration describes a non-standard setting that Myra has applied to a domain or to one of its subdomains. The entries are managed by Myra. The API offers them to customers for reading only, without create, update or delete. A customer sees the entries that Myra has made visible to the organization.

```go
type CustomConfiguration struct {
    ID           int             `json:"id,omitempty"`
    Created      *types.DateTime `json:"created,omitempty"`
    Modified     *types.DateTime `json:"modified,omitempty"`
    Type         string          `json:"type,omitempty"`
    Name         string          `json:"name,omitempty"`
    Value        string          `json:"value,omitempty"`
    Description  string          `json:"description,omitempty"`
    TicketNumber string          `json:"ticketNumber,omitempty"`
}
```

| Field | Type | Description|
|---|---|---|
| `ID` | int | ID is a unique identifier for an object. |
| `Created` | *types.DateTime | Created is a date type attribute with an `ISO 8601` format. It is set by the server when the entry is created. |
| `Modified` | *types.DateTime | Modified is a date type attribute with an `ISO 8601` format. It is set by the server on every change. |
| `Type` | string | The kind of setting: `feature`, `header` or `ssl_cipher` (constants `CustomConfigurationTypeFeature`, `CustomConfigurationTypeHeader` and `CustomConfigurationTypeSSLCipher`). |
| `Name` | string | The name of the setting. |
| `Value` | string | The value of the setting. It is free text, its content depends on `Type`. |
| `Description` | string | A free text that describes the setting. |
| `TicketNumber` | string | The number of the support ticket that belongs to the setting. It can be empty. |

## List
Entries exist on two levels: for the domain itself and for a single subdomain. Without parameters the listing operation returns the entries of the domain itself.

### Example
```go
configurations, err := api.ListCustomConfigurationsContext(ctx, domainId, nil)
if err != nil {
    log.Fatal(err)
}
```

Pass the name of a subdomain to get the entries of that subdomain instead. The entries of the domain itself are not part of that list.

### Example
```go
configurations, err := api.ListCustomConfigurationsContext(ctx, domainId, map[string]string{
    "subDomainName": "www.example.com",
})
if err != nil {
    log.Fatal(err)
}
```

| name | description | default |
|---|---|---|
| `subDomainName` | The name of the subdomain whose entries are returned. The API answers a subdomain the domain does not have with status 403 | the domain itself |

The list is not paginated: the API returns all visible entries of the requested level.

## Read
To read a single custom configuration, use its ID and the ID of its domain. It can be an entry of the domain itself or of one of its subdomains.

### Example
```go
configuration, err := api.GetCustomConfigurationContext(ctx, domainId, configurationId)
if err != nil {
    log.Fatal(err)
}
```

The API answers with status 403 when the domain has no entry with this ID or when the entry is not visible to the organization. The function returns it as `*APIError`.
