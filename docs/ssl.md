# SSL certificate

```go
type Certificate struct {
	ID           int             `json:"id,omitempty"`
	Created      *types.DateTime `json:"created,omitempty"`
	Modified     *types.DateTime `json:"modified,omitempty"`
	Subject      string          `json:"subject"`
	Algorithm    string          `json:"algorithm"`
	ValidFrom    *types.DateTime `json:"validFrom"`
	ValidTo      *types.DateTime `json:"validTo"`
	Fingerprint  string          `json:"fingerprint"`
	SerialNumber string          `json:"serialNumber"`
	Cert         string          `json:"cert,omitempty"`
}
```

| Field | Type | Description |  
|---|---|---|  
| `ID` | int | ID is a unique identifier for an object. This value is always a number type and cannot be set while inserting a new object. To update or delete a Certificate it is necessary to add this attribute to your object. |
| `Created` | *types.DateTime | Created is a date type attribute with an `ISO 8601` format. It will be created by the server after creating a new Certificate object. This value is only informational so it is not necessary to add this an attribute to any API call. |
| `Modified` | *types.DateTime | Identifies the version of the object. To ensure that you are updating the most recent version and not overwriting other changes, you always have to add modified for updates and deletions. This value is always a date type with an `ISO 8601` format. |  
| `Subject` | string | Shows the subject of the uploaded certificate. |  
| `Algorithm` | string | Contains the signature algorithm. |  
| `ValidFrom` | *types.DateTime | Time when the certificate starts to be valid. This property is a date type with an `ISO 8601` format. |  
| `ValidTo` | *types.DateTime | Time when the certificate expires. This property is a date type with an `ISO 8601` format. |  
| `Fingerprint` | string | Fingerprint of the certificate. |  
| `SerialNumber` | string | Serial number of the certificate. |  
| `Cert` | string | Cert contains the certificate. |  


```go
type SSLCertificate struct {
	*Certificate
	SubjectAlternatives  []string          `json:"subjectAlternatives"`
	Intermediates        []SSLIntermediate `json:"intermediates,omitempty"`
	Wildcard             bool              `json:"wildcard"`
	ExtendedValidation   bool              `json:"extendedValidation"`
	Subdomains           []string          `json:"subdomains,omitempty"`
	Key                  string            `json:"key,omitempty"`
	CertRefreshForced    bool              `json:"certRefreshForced,omitempty"`
	CertToRefresh        int               `json:"certToRefresh,omitempty"`
	SslConfigurationName string            `json:"sslConfigurationName,omitempty"`
    Managed              bool              `json:"managed"`
}
```

| Field | Type | Description |  
|---|---|---|  
| `SubjectAlternatives` | string | Contains a list of subdomains which can be validated using this certificate. This list also contains the CN of the subject. |  
| `Intermediates` | []SSLIntermediate | The intermediate certificates of the chain of trust. They are sent on create and update and validated when the certificate is saved (see [Validation: errors and warnings](#validation-errors-and-warnings)). A broken intermediate rejects the save, e.g. one with the wrong key or an invalid signature (`INTERMEDIATE_WRONG_KEY`, `INTERMEDIATE_SIGNATURE_INVALID`), one that is not a CA or one that has expired. A missing intermediate is a warning (`CHAIN_INTERMEDIATE_MISSING`). Certificates that do not belong to the chain are discarded with a warning (`CHAIN_UNRELATED_CERTIFICATES`) and the save goes through; only the verified chain is stored, starting with the issuer of the leaf. |  
| `Wildcard` | bool | This property shows whether the certificate is valid for multiple subdomains of a domain. The certificate needs to have a *.domain.tld subject to return true. |  
| `ExtendedValidation` | bool | True if the browser handles the certificate as extended validation. We use the OIDs from Google Chrome™ to measure the extended validation level. |  
| `Subdomains` | []string | A list of subdomains assigned to this certificate. |  
| `Key` | string | The unencrypted private key that matches your certificate. |  
| `CertRefreshForced` | bool | Every time a certificate is refreshed with another non-matching certificate the operation is interrupted with an error. Setting certRefreshForced will ignore such errors and refresh the certificate anyway. Please use it only, if you are sure you can ignore an error when refreshing a certificate. |  
| `CertToRefresh` | int | This property allows you to update an already existing certificate with a new one without changing IP addresses, the value has to be the ID of the cert that should be refreshed. |
| `SslConfigurationName` | string | This property allows you to set a specific ssl configuration. default `Myra-Global-TLS-Default`, valid values are `Myra-Global-TLS-Default`, `2023-mozilla-intermediate`, `2023-mozilla-modern`. |
| `Managed` | bool | Indicates whether this certificate is managed by Myra or not. Managed certificates are issued and renewed through [SSL certificate requests](./ssl_certificate_request.md). |


```go
type SSLIntermediate struct {
	*Certificate
	Issuer string `json:"issuer"`
}
```

| Field | Type | Description |  
|---|---|---|  
| `Issuer` | string |  |  


## Validate
The validation checks a certificate upload and saves nothing. It takes the object `CreateSSLCertificateContext` or `UpdateSSLCertificateContext` would take and returns what the API found in it. Use it to show the problems of an upload before it is sent.

The API does not offer this operation everywhere yet. Where it is missing, the call returns an `*APIError`.

What the API checks depends on the passed object:

| Passed object | `Operation` of the result | What is checked |
|---|---|---|
| Without `ID` and `CertToRefresh` | `create` | A new upload. |
| With `CertToRefresh`, without `ID` | `renew` | The renewal of the certificate with that ID. |
| With `ID` | `updateIntermediates` | The passed intermediates against the stored certificate with that ID. `Cert` and `Key` of the passed object are not read. |

Every attribute is optional. A certificate can be checked before its key is at hand: the checks that need the key are then listed in `Pending` and `Complete` is false.

An object with `ID` and without intermediates leaves nothing to check. The result is then valid and complete and has no findings. It says nothing about the stored certificate.

### Example
```go
ssl := &myrasec.SSLCertificate{
    Certificate: &myrasec.Certificate{
        Cert: crt,
    },
    Key: key,
}

validation, err := api.ValidateSSLCertificateContext(ctx, ssl, domainId)
if err != nil {
    log.Fatal(err)
}

for _, finding := range validation.Findings {
    log.Printf("%s %s at %s: %s", finding.Severity, finding.Code, finding.PropertyPath, finding.Message)
}

if !validation.Valid {
    log.Fatal("the API would refuse this upload")
}
```

An upload the API would refuse is no error. The function returns the result with `Valid` false and the reasons in `Findings`. It returns an `*APIError` when the checks could not run at all. The API answers these cases with status 403:

- The user may not manage the certificates of the domain.
- The certificate named by `ID` or `CertToRefresh` does not exist or belongs to another domain.
- The user may not edit the certificate named by `ID`.

The API runs the checks again when the certificate is saved. A valid result does not guarantee that a later save succeeds: the certificate can expire in between and a save checks more than the upload itself, for example the assigned subdomains.

```go
type SSLCertificateValidation struct {
    Operation     string                                 `json:"operation"`
    Valid         bool                                   `json:"valid"`
    Complete      bool                                   `json:"complete"`
    Findings      []SSLCertificateValidationFinding      `json:"findings"`
    Pending       []SSLCertificateValidationPendingCheck `json:"pending"`
    SelectedChain []string                               `json:"selectedChain"`
    RemovedRoots  []string                               `json:"removedRoots"`
    Unrelated     []string                               `json:"unrelated"`
    EvaluatedAt   *types.DateTime                        `json:"evaluatedAt,omitempty"`
}
```

| Field | Type | Description |
|---|---|---|
| `Operation` | string | What saving the passed object would do: `create`, `renew` or `updateIntermediates` (constants `SSLCertificateOperationCreate`, `SSLCertificateOperationRenew` and `SSLCertificateOperationUpdateIntermediates`). |
| `Valid` | bool | True when no finding has the severity `block` and no check is pending. |
| `Complete` | bool | False while a check could not run, see `Pending`. |
| `Findings` | []SSLCertificateValidationFinding | The results of the checks. |
| `Pending` | []SSLCertificateValidationPendingCheck | The checks that could not run because input is missing or unreadable. |
| `SelectedChain` | []string | The request fields that hold the intermediates the API would save, the field with the issuer of the certificate first, for example `intermediates[1].cert`. |
| `RemovedRoots` | []string | The request fields that hold a root certificate. The API does not save root certificates. |
| `Unrelated` | []string | The request fields that hold a certificate that is not part of the chain of the certificate. |
| `EvaluatedAt` | *types.DateTime | The time the checks ran at. Checks of the validity period refer to it. |

`SelectedChain`, `RemovedRoots` and `Unrelated` name request fields, not certificates. Each list names a field once. A field that holds several certificates can be in more than one list: `intermediates[0].cert` with an intermediate and a root certificate is in `SelectedChain` and in `RemovedRoots`. `cert` is named when the certificate field carries certificates of its chain. A field in `RemovedRoots` does not have to be dropped from the upload, the API leaves the root certificate out by itself.

```go
type SSLCertificateValidationFinding struct {
    Code         string                             `json:"code"`
    Severity     string                             `json:"severity"`
    PropertyPath string                             `json:"propertyPath"`
    Parameters   SSLCertificateValidationParameters `json:"parameters,omitempty"`
    Message      string                             `json:"message,omitempty"`
}
```

| Field | Type | Description |
|---|---|---|
| `Code` | string | The code of the result, for example `LEAF_EXPIRED`, `LEAF_EXPIRES_SOON`, `KEY_CERTIFICATE_MISMATCH` or `CHAIN_INTERMEDIATE_MISSING`. The API defines the codes and can add new ones. |
| `Severity` | string | `block` makes the upload invalid, `warn` leaves it valid (constants `SSLCertificateFindingBlock` and `SSLCertificateFindingWarn`). Read the severity from this field, not from the code. |
| `PropertyPath` | string | The request field the finding belongs to: `cert`, `key`, `password`, `intermediates[n].cert`, `intermediates` for the chain as a whole or `id` for the stored certificate. |
| `Parameters` | SSLCertificateValidationParameters | The values the text of the finding is built from, for example `subject`, `date`, `days`, `count` or `index`. Nil when the finding has none. |
| `Message` | string | The text of the finding. The API chooses the language: English unless `SetLanguage` set another one. The API returns the texts in separate lists, the SDK copies the matching one here. Empty when the answer carried no text for the finding. Use `Code` to tell findings apart, the texts can change. |

```go
type SSLCertificateValidationPendingCheck struct {
    Check  string `json:"check"`
    Reason string `json:"reason"`
}
```

| Field | Type | Description |
|---|---|---|
| `Check` | string | The check that could not run: `certificate`, `keyMatch` or `chain`. |
| `Reason` | string | Why it could not run: `CERTIFICATE_MISSING`, `CERTIFICATE_UNREADABLE`, `KEY_MISSING` or `KEY_UNUSABLE`. |

## Create
To upload and assign a new certificate send a SSLCertificate object without the attributes "id", "created" and "modified". All attributes are generated by the server and will be returned after that.

### Example
```go
crt := `
-----BEGIN CERTIFICATE-----
MIIB5jCCAUegAwIBAgIBATAKB........
.................................
.................................
.................................
......AQ==
-----END CERTIFICATE-----```
key := `
-----BEGIN EC PRIVATE KEY-----
MIHcAgEBBEIAcIS..................
.................................
.................................
......oO1fcQw==
-----END EC PRIVATE KEY-----```

ssl := &myrasec.SSLCertificate{
    Certificate: &myrasec.Certificate{
        Cert: crt,
    },
    Key: key,
    Subdomains: []string{
        "www.example.com",
    },
}
cert, err := api.CreateSSLCertificateContext(ctx, ssl, "example.com")
if err != nil {
    log.Fatal(err)
}
```

### Validation: errors and warnings
The API checks every uploaded certificate, key and chain when it is saved (create, renewal with `certToRefresh` and an update of the intermediates). To check an upload before saving it, call [`ValidateSSLCertificateContext`](#validate): it runs the same checks without storing anything. The save checks again.

- A blocking result rejects the request and nothing is stored. The error is an `*APIError` whose `Violations` carry, per result, the field (`Path`, e.g. `cert`, `key`, `intermediates[0].cert`), the stable `Code` (e.g. `LEAF_EXPIRED`), the `Translations` (`en`, `de`) and the `Parameters` of the message. `err.Error()` renders each as `path: message [CODE]`. The warnings of the same check come with it in `Warnings`, so a rejected save shows every result at once.
- A warning (e.g. `CHAIN_INTERMEDIATE_MISSING`, `CHAIN_UNRELATED_CERTIFICATES`, `LEAF_EXPIRES_SOON`) does not fail the request. `CreateSSLCertificateWithWarningsContext` and `UpdateSSLCertificateWithWarningsContext` return the warnings next to the saved certificate; `CreateSSLCertificateContext` and `UpdateSSLCertificateContext` drop them. Warnings come only with the response of the save that triggered them; reading a certificate (`GetSSLCertificateContext`, `ListSSLCertificatesContext`) never returns them.

```go
cert, warnings, err := api.CreateSSLCertificateWithWarningsContext(ctx, ssl, domainId)
if err != nil {
    var apiErr *myrasec.APIError
    if errors.As(err, &apiErr) {
        for _, v := range apiErr.Violations {
            log.Printf("%s: %s [%s]", v.Path, v.Message, v.Code)
        }
        for _, w := range apiErr.Warnings {
            log.Printf("warning: %s", w)
        }
    }
    log.Fatal(err)
}
for _, w := range warnings {
    log.Printf("warning: %s", w)
}
```

## List
The listing operation returns a list of SSL certificates for the passed domainId.

### Example
```go
api.ListSSLCertificatesContext(ctx, domainId, nil)
if err != nil {
    log.Fatal(err)
}
```

It is possible to pass a map of parameters (`map[string]string`) to the `ListSSLCertificatesContext` function.

| Name | Description | Default |
|---|---|---|
| `page` | Specify the page of the result | 1 |
| `pageSize` | Specify the amount of results in the response | 50 |

## Read
The read operation returns a single SSL certificate by it's ID
```go
cert, err := api.GetSSLCertificateContext(ctx, domaindId, certId)
if err != nil {
    log.Fatal(err)
}
```

## Update
Updating a SSL certificate is very similar to creating a new one. You will need to provide the generated "id" and "modified" attributes to identify the version of object you are trying to update.  
Setting the certToRefresh, will update the existing certificate without changing its assigned IPs.  
Every time a certificate is refreshed with another non-matching certificate the operation is interrupted with an error. Setting certRefreshForced will ignore such errors and refresh the certificate
anyway. Please use it only, if you are sure you can ignore an error when refreshing a certificate

### Example
```go
ssl := &myrasec.SSLCertificate{
    ID:   0000,
    Modified: &types.DateTime{
        Time: modified,
    },
    SubDomains: []string{
        "www.example.com", 
        "example.com",
    },
}

cert, err := api.UpdateSSLCertificateContext(ctx, ssl, "example.com")
if err != nil {
    log.Fatal(err)
}
```

## Delete
It is not necessary to delete a certificate. When a certificate has not been assigned to any subdomain for more than one week it will be automatically removed.
`DeleteSSLCertificateContext` deletes a certificate right away. You will need to provide the "id" and "modified" attributes, as for an update.

The delete releases the IP addresses of the certificate and its ID can no longer be used as `CertToRefresh`. To replace a certificate, create its successor with `CertToRefresh` and do not delete the old certificate first: the API removes it as part of the refresh.

Deleting the last certificate of a managed [SSL certificate request](./ssl_certificate_request.md) can delete the request too. Its automatic renewal ends with it.

The API refuses to delete a certificate that still has subdomains assigned. The function therefore sends two requests: an update that removes all subdomains from the certificate, then the delete.

- The function returns the certificate as the update returned it: without subdomains, as it was right before the delete.
- The update sends no intermediates, the API keeps the stored chain. A chain that is sent is validated again, so an intermediate that expired since the upload would reject the update.
- Once the update succeeded the passed object is changed too: it loses its subdomains and takes the "modified" value the update returned.
- An error of the delete request comes back wrapped, `errors.As` still finds the `*APIError`. At that point the subdomains are already removed. When the API refused the delete, the certificate still exists and the same object can be passed again. When the answer got lost, for example in a timeout, the certificate can be deleted all the same: read it again before a second call.

Up to v2.66.0 the function only removed the subdomains and left the certificate in place. To do only that, use `UpdateSSLCertificateContext` with an empty list of subdomains.

### Example
```go
ssl, err := api.GetSSLCertificateContext(ctx, domainId, certId)
if err != nil {
    log.Fatal(err)
}

deleted, err := api.DeleteSSLCertificateContext(ctx, ssl, domainId)
if err != nil {
    log.Fatal(err)
}

log.Println(deleted.ID)
```