# Domain verification

A domain whose name overlaps with a verified domain of another organization is created pending verification. It is stored, but nothing is published for it and it gets no certificates until the ownership is verified. That happens when a TXT record is found at one of the names the API returns or when the Myra support verifies the domain.

`Domain.Verified` (see [Domain](./domain.md)) tells whether a domain is verified. The verification status described here tells why it is not and what resolves it.

```go
type DomainVerification struct {
	Verified                bool            `json:"verified"`
	Blocker                 string          `json:"blocker,omitempty"`
	RecordNames             []string        `json:"recordNames,omitempty"`
	RecordValue             string          `json:"recordValue,omitempty"`
	ConflictingNames        []string        `json:"conflictingNames,omitempty"`
	ParentNSAtMyra          *bool           `json:"parentNsAtMyra,omitempty"`
	LastCheckedAt           *types.DateTime `json:"lastCheckedAt,omitempty"`
	LastCheckResult         string          `json:"lastCheckResult,omitempty"`
	VerifiedAt              *types.DateTime `json:"verifiedAt,omitempty"`
	VerifiedBy              string          `json:"verifiedBy,omitempty"`
	ForeignDescendantsExist bool            `json:"foreignDescendantsExist"`
}
```

All attributes are read-only. The API omits attributes without a value: a domain that was verified on creation carries `Verified`, `ForeignDescendantsExist` and empty `RecordNames` and `ConflictingNames` only.

| Field | Type | Description|
|---|---|---|
| `Verified` | bool | Shows whether the domain is verified. Only verified domains are published and get certificates. |
| `Blocker` | string | Why the domain is pending, see the list below. Empty for a verified domain. |
| `RecordNames` | []string | The names at which the TXT record may be published, in the order they are checked. One of them is enough. Empty for a domain that was verified on creation. |
| `RecordValue` | string | The value of the TXT record. Empty when the domain has none: the Myra support has to verify the domain then. |
| `ConflictingNames` | []string | For the blockers `name_conflict` and `record_conflict`: the DNS record names of this domain that another organization holds too. They have to be resolved before a check can verify the domain. |
| `ParentNSAtMyra` | *bool | Whether the parent zone is delegated to the Myra name servers, as seen by the last check. It tells where the TXT record belongs: in the DNS records managed at Myra or at an external DNS provider. `nil` until the first check. |
| `LastCheckedAt` | *types.DateTime | When the TXT record was checked last. |
| `LastCheckResult` | string | The result of the last check, see the list below. |
| `VerifiedAt` | *types.DateTime | When the domain was verified. `nil` for a domain that was verified on creation. |
| `VerifiedBy` | string | How the domain was verified: `txt` (`DomainVerifiedByTXT`, the TXT record was found) or `agent` (`DomainVerifiedByAgent`, the Myra support verified it). Empty for a domain that was verified on creation. |
| `ForeignDescendantsExist` | bool | Whether verified domains or DNS zones of other organizations exist below this domain. The API evaluates it for verified domains only: `false` on a pending domain does not prove that there are none. |

### Blocker
| Value | Constant | Description |
|---|---|---|
| `foreign_parent` | `DomainVerificationBlockerForeignParent` | The nearest verified domain above the name belongs to another organization. |
| `foreign_child` | `DomainVerificationBlockerForeignChild` | A verified domain or DNS zone of another organization exists below the name. |
| `name_conflict` | `DomainVerificationBlockerNameConflict` | The name itself is a DNS record in a verified domain of another organization. |
| `record_conflict` | `DomainVerificationBlockerRecordConflict` | A DNS record of the domain collides with a record of a verified domain of another organization. |
| `manual_revoked` | `DomainVerificationBlockerManualRevoked` | The Myra support revoked the verification. Only the support can verify the domain again. |
| `needs_review` | `DomainVerificationBlockerNeedsReview` | The domain has no TXT record value to publish. The Myra support has to verify it. |

### Result of the last check
| Value | Constant | Description |
|---|---|---|
| `not_checked` | `DomainVerificationResultNotChecked` | No check has run yet. |
| `not_found` | `DomainVerificationResultNotFound` | No TXT record was found at any of the record names. |
| `wrong_value` | `DomainVerificationResultWrongValue` | A TXT record was found, but with another value. |
| `dns_error` | `DomainVerificationResultDNSError` | The DNS lookup failed. |
| `found` | `DomainVerificationResultFound` | The TXT record was found with the expected value. |

## Read
Returns the verification status of a domain. Reading the status does not trigger a check for the TXT record.

### Example
```go
domainId := 1234

verification, err := api.GetDomainVerificationContext(ctx, domainId)
if err != nil {
    log.Fatal(err)
}

revoked := verification.Blocker == myrasec.DomainVerificationBlockerManualRevoked
if !verification.Verified && !revoked && verification.RecordValue != "" {
    log.Printf("Publish a TXT record with the value %q at one of %v", verification.RecordValue, verification.RecordNames)
}
```

A domain whose verification was revoked by the Myra support (`manual_revoked`) can still carry a record value. Publishing the TXT record does not verify it again, only the support can.

With caching enabled (`EnableCaching`) a repeated read is answered from the cache until the entry expires. Disable caching or keep the TTL short when polling the status.

## Check
Asks the API to look for the TXT record of a domain that is pending verification. The check runs in the background: the function returns `nil` once the check is queued and the result shows up in the verification status. The API checks pending domains on its own as well, so a request only shortens the wait. Repeated requests are merged into one check.

The request needs the permission to edit the domain.

### Example
```go
domainId := 1234

if err := api.CheckDomainVerificationContext(ctx, domainId); err != nil {
    log.Fatal(err)
}
```

The API refuses the request with status `409` when a check cannot verify the domain. The returned `*myrasec.APIError` carries a violation with one of these codes:

| Code | Constant | Description |
|---|---|---|
| `DOMAIN_VERIFICATION_ALREADY_VERIFIED` | `DomainVerificationCodeAlreadyVerified` | The domain is verified. |
| `DOMAIN_VERIFICATION_MANUAL_REVOKED` | `DomainVerificationCodeManualRevoked` | The Myra support revoked the verification. Only the support can verify the domain again. |
| `DOMAIN_VERIFICATION_TOKEN_MISSING` | `DomainVerificationCodeTokenMissing` | The domain has no TXT record value to publish. The Myra support has to verify it. |
| `DOMAIN_VERIFICATION_CHECKED_RECENTLY` | `DomainVerificationCodeCheckedRecently` | The last check ran less than a minute ago. Request the check again later. |
| `DOMAIN_VERIFICATION_VERIFICATION_MISSING` | `DomainVerificationCodeVerificationMissing` | The domain is not verified and has no verification record, so there is no TXT record a check could look for. |

```go
err := api.CheckDomainVerificationContext(ctx, domainId)

var apiErr *myrasec.APIError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict && len(apiErr.Violations) > 0 {
    switch apiErr.Violations[0].Code {
    case myrasec.DomainVerificationCodeAlreadyVerified:
        // nothing to do
    case myrasec.DomainVerificationCodeCheckedRecently:
        // request the check again in a minute
    }
}
```
