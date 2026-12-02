# Domain

```go
type Domain struct {
	ID             int             `json:"id,omitempty"`
	Created        *types.DateTime `json:"created,omitempty"`
	Modified       *types.DateTime `json:"modified,omitempty"`
	Name           string          `json:"name"`
	AutoUpdate     bool            `json:"autoUpdate"`
	AutoDNS        bool            `json:"autoDns"`
	Paused         bool            `json:"paused"`
	PausedUntil    *types.DateTime `json:"pausedUntil,omitempty"`
	Environment    string          `json:"environment,omitempty"`
	Template       string          `json:"template,omitempty"`
	Locked         bool            `json:"locked,omitempty"`
	Maintenance    bool            `json:"maintenance,omitempty"`
	OrganizationID int             `json:"organizationId,omitempty"`
	TagID          int             `json:"tagId,omitempty"`
	Reversed       bool            `json:"reversed"`
	Verified       *bool           `json:"verified,omitempty"`
}
```
| Field | Type | Description|
|---|---|---|
| `ID` | int | ID is a unique identifier for an object. This value is always a number type and cannot be set while inserting a new object. To update or delete a Domain it is necessary to add this attribute to your object. |
| `Created` | *types.DateTime | Created is a date type attribute with an `ISO 8601` format. Created will be created by the server after creating a new Domain object. This value is informational so it is not necessary to add this attribute to any API call. |
| `Modified` | *types.DateTime | Identifies the version of the object. To ensure that you are updating the most recent version and not overwriting other changes, you always have to add modified for updates and deletes. This value is always a date type with an `ISO 8601` format. |
| `Name` | string | Identifies the domain by its name. The value cannot be changed after creation. To change a typo you need to remove and recreate the domain. |
| `AutoUpdate` | bool | Shows if the current domain has autoUpdate activated. If autoUpdate is deactivated changes on your configuration are not deployed until you reactivate autoUpdate. This is primary used to change a lot of settings at once to prevent Myra to deploy a half done configuration. In some cases Myra support also deactivates this option to prevent Myra system from removing special configuration settings. Please note that turning autoUpdate off is not correlated to database transactions. This means that any changes are saved but not deployed. |
| `AutoDNS` | bool | If AutoDNS flag is set while creating a new domain Myra tries to get a list of subDomains for this domain. Depending on your DNS provider configuration this may fail or return a incomplete list. For best results Myra recommends to use the subDomain API to create DNS records. |
| `Paused` | bool | Shows if the domain is currently in pause mode. |
| `PausedUntil` | *types.DateTime | Shows the date when Myra protection will be reactivated automatically. |
| `Environment` | string | The environment of the domain: `live` or `test` (constants `DomainEnvironmentLive` and `DomainEnvironmentTest`). The API reads it on update only, a new domain is created as `live`. An update without it sets the domain to `live`, see [Update](#update). |
| `Template` | string | A text the API stores with the domain. It is written on create and on every update: an update without it removes the stored value, see [Update](#update). |
| `Locked` | bool | Shows whether the domain is locked. The API refuses changes to a locked domain and to most of the objects that belong to it, like DNS records, settings, WAF rules, maintenances and tag assignments. Read-only. |
| `Maintenance` | bool | Shows whether at least one maintenance of the domain is marked as active (`Active` of a maintenance). The API reports it for a domain with an active DNS record only. Read-only. |
| `OrganizationID` | int | The ID of the organization the domain belongs to. Read-only. |
| `TagID` | int | The ID of a tag that is assigned to the domain as a whole. Only the list fills it and only for the tag type passed as `tagType`, see [List](#list). Read-only. |
| `Reversed` | bool | Indicates whether the domain is reversed. |
| `Verified` | *bool | Shows whether the ownership of the domain is verified. A domain that is not verified (`false`) is stored but not published and gets no certificates, no statistics and no cache clears. A domain is created this way when its name overlaps with a domain of another account; the support can also revoke the verification of an existing domain. The dashboard shows the reason and what resolves it (a TXT record or the support). Read-only, ignored on writes. `IsPendingVerification()` reports the state; it is `false` when the API did not return the attribute. The reason and the TXT record are part of the [verification status](./domain_verification.md). |


## Create
To create a new domain it is necessary to send a Domain object without the attributes "id" and "modified".
Both attributes will be generated by the server and returned after a successful insert is done.

### Example
```go
newDomain := &myrasec.Domain{
    Name: "example.com",
}

d, err := api.CreateDomainContext(ctx, newDomain)
if err != nil {
    panic(err)
}
```


## List
The listing operation returns a list of domains. The list contains domains for the account you are accessing the API with and also all foreign domains you are allowed to manage.

### Example
```go
domains, err := api.ListDomainsContext(ctx, nil)
if err != nil {
    panic(err)
}
```

It is possible to pass a map of parameters (`map[string]string`) to the `ListDomainsContext` function.

| name | description | default |
|---|---|---|
| `search` | Filter by the specified search query | null |
| `tagType` | A tag type: `CONFIG`, `WAF`, `CACHE` or `INFORMATION`, in upper or lower case. Fills `TagID` of every domain that has a tag of this type assigned as a whole, with one of them when the domain has several. It does not filter the list. The API ignores an unknown type. | null |
| `page` | Specify the page of the result | 1 |
| `pageSize` | Specify the amount of results in the response | 50 |

## Read
The read operation returns a single domain by it's ID
```go
domain, err := api.GetDomainContext(ctx, domainId)
if err != nil {
    panic(err)
}
```

## Update
Updating a domain is very similar to creating a new one. The main difference is that an update will need
the generated "id" and "modified" attributes to identify the object you are trying to update.

***Updating a domain changes the `AutoUpdate` flag, `Environment` and `Template`. No other value is changed.***

The API does not merge an update with the stored domain. An update without `Environment` sets the domain to `live` and an update without `Template` removes the stored value. Read the domain, change it and send it back:

### Example
```go
domain, err := api.GetDomainContext(ctx, domainId)
if err != nil {
    panic(err)
}

domain.AutoUpdate = false

d, err := api.UpdateDomainContext(ctx, domain)
if err != nil {
    panic(err)
}
```


## Delete
For deleting a domain it is only necessary to send the "id" and "modified" attributes as body content.

***Removing a domains also removes all configurations on Myra!
This could lead to an outage of your online presence. Please make sure that you are prepared for it. If unsure contact Myra support.***

### Example
```go
domain := &myrasec.Domain{
    ID:   0000,
    Name: "example.com",
}
d, err := api.DeleteDomainContext(ctx, domain)
if err != nil {
    panic(err)
}
```

## Fetch a domain by a domain name
It is possible to fetch a single domain struct by passing the domain name to the `FetchDomainContext` function. 

### Example
```go
domain, err := api.FetchDomainContext(ctx, "example.com")
if err != nil {
    panic(err)
}
```

## Fetch a domain by a subdomain name
It is possible to fetch a single domain struct by passing a subdomain name to the `FetchDomainForSubdomainNameContext` function. 

### Example
```go
domain, err := api.FetchDomainForSubdomainNameContext(ctx, "www.example.com")
if err != nil {
    panic(err)
}
```