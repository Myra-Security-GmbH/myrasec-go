# Audit log

The audit log of an organization records who changed what and when: every create, change and delete of an object of the organization, the logins and logouts of its users and the exports of the audit log itself. It is read-only.

The API offers the audit log to organizations that have this feature enabled and to administrators of the organization only. An organization with support agents of its own, such as a partner organization, has no audit log. The API answers a request it does not allow with status 403, which the SDK returns as `*APIError`.

```go
type AuditLogEvent struct {
    ID            string            `json:"id,omitempty"`
    Created       *types.DateTime   `json:"created,omitempty"`
    Username      string            `json:"username,omitempty"`
    DisplayName   string            `json:"displayName,omitempty"`
    ActorType     string            `json:"actorType,omitempty"`
    Action        string            `json:"action,omitempty"`
    TableName     string            `json:"tableName,omitempty"`
    Category      string            `json:"category,omitempty"`
    DomainName    string            `json:"domainName,omitempty"`
    SubDomainName string            `json:"subDomainName,omitempty"`
    AllSubDomains bool              `json:"allSubDomains,omitempty"`
    IdentPath     map[string]string `json:"identPath,omitempty"`
    Changes       []AuditLogChange  `json:"changes,omitempty"`
}

type AuditLogChange struct {
    FieldName string `json:"fieldName,omitempty"`
    ValueFrom string `json:"valueFrom,omitempty"`
    ValueTo   string `json:"valueTo,omitempty"`
}
```

An event is what one performer did to one object at one time.

| Field | Type | Description|
|---|---|---|
| `ID` | string | Identifies the event. It is a text, not a number. |
| `Created` | *types.DateTime | The time of the event in `ISO 8601` format. |
| `Username` | string | Who acted: the login of a user, a label for a support agent or the name of an automated process. |
| `DisplayName` | string | The name to show for `Username`, for example the name of the user. The same value as `Username` when the API has no other name. |
| `ActorType` | string | Who acted: `user` (a user of the organization), `agent` (a support agent who acted for the organization) or `system` (an automated process of Myra). The constants `AuditLogActorTypeUser`, `AuditLogActorTypeAgent` and `AuditLogActorTypeSystem` hold the values. |
| `Action` | string | What happened: `create`, `modify`, `delete`, `login`, `logout`, `login_failed` or `export` (constants `AuditLogActionCreate` to `AuditLogActionExport`). |
| `TableName` | string | The kind of the object, as the API stores it, for example `DnsRecord`. |
| `Category` | string | The group the kind of the object belongs to: `domain_dns`, `cdn_security`, `certificates`, `users_access`, `organization`, `tags`, `network` or `other` (constants `AuditLogCategoryDomainDNS` to `AuditLogCategoryOther`). |
| `DomainName` | string | The domain the object belongs to, in lower case. Empty for an object that belongs to no domain, like a user. |
| `SubDomainName` | string | The subdomain the object belongs to, in lower case and without a trailing dot. Empty for an object that belongs to no subdomain and when `AllSubDomains` is set. |
| `AllSubDomains` | bool | True when the object applies to all subdomains of the domain, like a setting made on the domain level. |
| `IdentPath` | map[string]string | Where the object belongs to, as the API stores it. The keys are short codes for the kind of an entry, for example `D` for the domain and `S` for the subdomain. `DomainName` and `SubDomainName` are read from it. This value is informational: the API cuts an entry at a comma, so a name that contains one arrives incomplete. |
| `Changes` | []AuditLogChange | The fields of the object that changed, see below. The API leaves out fields with secret values, so the list can hold fewer fields than the change had and can be empty. |

| Field | Type | Description|
|---|---|---|
| `FieldName` | string | The name of the field, as the API stores it. |
| `ValueFrom` | string | The value before the change. Empty when the field had no value or an empty one, the API does not tell these apart. |
| `ValueTo` | string | The value after the change. Empty when the field has no value or an empty one. |

## List
The listing operation returns events of the audit log. Without a `sort` parameter the newest event comes first.

### Example
```go
events, err := api.ListAuditLogEventsContext(ctx, map[string]string{
    "dateFrom":   "2026-01-01",
    "dateTo":     "2026-01-10",
    "actions":    myrasec.AuditLogActionCreate + "," + myrasec.AuditLogActionDelete,
    "domainName": "example.com",
})
if err != nil {
    log.Fatal(err)
}

for _, event := range events {
    log.Printf("%s %s %s %s", event.Created.Format(time.RFC3339), event.Username, event.Action, event.TableName)
}
```

It is possible to pass a map of parameters (`map[string]string`) to the `ListAuditLogEventsContext` function

| name | description | default |
|---|---|---|
| `dateFrom` | The start of the time range in `ISO 8601` format: a date (`2026-01-10`), optionally with a time and an offset (`2026-01-10T09:00:00+01:00`). A value without an offset is read in the time zone of the API | 30 days before the end of the range |
| `dateTo` | The end of the time range, in the same format. A date without a time covers the whole day | the time of the request |
| `search` | Filter by the specified search query, matched against the username, the kind of the object, the names of the changed fields, their values and the ident path | null |
| `usernames` | Only events of these performers: one or more values of `Username`, separated by commas | all performers |
| `performers` | Only events of these performers, see [Performers](#performers) | all performers |
| `actions` | Only events with one of these actions, separated by commas | all actions |
| `categories` | Only events of one of these categories, separated by commas | all categories |
| `domainName` | Only events of objects of this domain. A plain host name: pass an internationalized name in its ASCII form (punycode) | null |
| `subDomainName` | Only events of objects of this subdomain, with or without a trailing dot. A plain host name, like `domainName` | null |
| `sort` | `created`, `username`, `action` or `category`, optionally followed by a colon and the direction `asc` or `desc`, for example `username:desc`. Without a direction the order is ascending: `created` alone returns the oldest event first. Several entries are separated by a comma | `created:desc` |
| `page` | Specify the page of the result | 1 |
| `pageSize` | Specify the amount of results in the response, up to 500 | 50 |

The function returns one page. There is no page size that returns all events: the API refuses `-1` and every value above 500. Any other value that is not a whole number above 0 is ignored and the default applies, for `page` as well. Read page after page until a page holds fewer events than the page size. Set `dateFrom` and `dateTo` for that: without them the range ends at the time of each request, so it moves between the pages.

The time range covers at most 31 days. To read a longer period, split it into windows of at most 31 days (one per month, for example) and read every window page by page: keep `dateFrom` and `dateTo` of the window the same for all its pages and stop at the first page that holds fewer events than the page size. One request per window is not enough: it returns the first page only and misses every event after it.

```go
const pageSize = 500

params := map[string]string{
    "dateFrom": "2026-01-01",
    "dateTo":   "2026-01-31",
    "sort":     "created:asc",
    "pageSize": strconv.Itoa(pageSize),
}

var events []myrasec.AuditLogEvent

for page := 1; ; page++ {
    params["page"] = strconv.Itoa(page)

    pageEvents, err := api.ListAuditLogEventsContext(ctx, params)
    if err != nil {
        log.Fatal(err)
    }

    events = append(events, pageEvents...)

    if len(pageEvents) < pageSize {
        break
    }
}
```

The example reads the oldest event first. With the default order an event that is written while the pages are read moves every later event one position down, so the last event of a page comes again on the next one. That matters for a window that includes the present.

The alternative is one [export](#export) per window: the file holds all events of the window without pages.

The API answers parameters it refuses with status 400 and the reasons as violations: a range of more than 31 days, a `dateFrom` after `dateTo`, a date it cannot read, an unknown action or category, a `domainName` or `subDomainName` that is not a plain host name, a `performers` value that is not the `FilterValue` of a performer, more than 100 performers and a page size out of range. The SDK returns them as `*APIError`:

```go
var apiErr *myrasec.APIError
if errors.As(err, &apiErr) {
    for _, violation := range apiErr.Violations {
        log.Printf("%s: %s", violation.Path, violation.Message)
    }
}
```

The API refuses an unknown sort attribute or direction too. The violation has no `Path` then, only a `Message`.

## Performers
A performer is somebody with at least one event in the audit log. The list of the performers serves to filter the events by who acted.

```go
type AuditLogUser struct {
    Username    string `json:"username,omitempty"`
    DisplayName string `json:"displayName,omitempty"`
    ActorType   string `json:"actorType,omitempty"`
    FilterValue string `json:"filterValue,omitempty"`
}
```

| Field | Type | Description|
|---|---|---|
| `Username` | string | The performer, the same value as `Username` of an event. |
| `DisplayName` | string | The name to show for `Username`. |
| `ActorType` | string | `user`, `agent` or `system`, as for an event. |
| `FilterValue` | string | The value that selects this performer in the `performers` parameter. Pass it as it is. |

### Example
```go
users, err := api.ListAuditLogUsersContext(ctx, map[string]string{"search": "doe"})
if err != nil {
    log.Fatal(err)
}
```

It is possible to pass a map of parameters (`map[string]string`) to the `ListAuditLogUsersContext` function

| name | description | default |
|---|---|---|
| `search` | Filter by the specified search query, matched against the username | null |
| `page` | Specify the page of the result | 1 |
| `pageSize` | Specify the amount of results in the response, up to 500 | 50 |

To read the events of one or more performers, add their `FilterValue` to the parameters with `WithAuditLogPerformers`. The function returns a copy of the passed map:

```go
// Without values WithAuditLogPerformers removes the filter. A search that found nobody
// would list the events of everybody, so it ends here.
if len(users) == 0 {
    log.Fatal("no performer matches the search")
}

values := make([]string, 0, len(users))
for _, user := range users {
    values = append(values, user.FilterValue)
}

params := myrasec.WithAuditLogPerformers(map[string]string{"dateFrom": "2026-01-01", "dateTo": "2026-01-31"}, values...)

events, err := api.ListAuditLogEventsContext(ctx, params)
if err != nil {
    log.Fatal(err)
}
```

A call without values clears the filter, it does not select nobody: called without a `FilterValue`, `WithAuditLogPerformers` returns parameters without a performers filter and the API returns the events of all performers. Check that the search found at least one performer before requesting the events, as the example does.

The API accepts up to 100 performers in one request. `WithAuditLogPerformers` sends every performer as a parameter of its own, because the name of a performer can contain a comma. That is the difference to `usernames`, which the API splits at every comma. A user and a support agent with the same name are two performers with two values.

## Export
The export returns the events of the audit log as a file. The format is `csv`, `json` or `txt` (constants `AuditLogExportFormatCSV`, `AuditLogExportFormatJSON` and `AuditLogExportFormatTXT`).

### Example
```go
file, err := api.ExportAuditLogContext(ctx, myrasec.AuditLogExportFormatCSV, map[string]string{
    "dateFrom": "2026-01-01",
    "dateTo":   "2026-01-31",
})
if err != nil {
    log.Fatal(err)
}

if err := os.WriteFile("audit-log.csv", []byte(file), 0o600); err != nil {
    log.Fatal(err)
}
```

The parameters are those of the list without `page` and `pageSize`: the file holds all events that match. The rules for the time range are the same, so one export covers up to 31 days. In `csv` and `txt` all times are in UTC. `json` carries the times as the list returns them, with their offset.

| format | content |
|---|---|
| `csv` | A line with the column names, then one line per changed field. An event without changes has one line. The file starts with a byte order mark and uses commas as separators. A value that a spreadsheet program would read as a formula has a leading `'`. |
| `json` | A list of events with the attributes of `AuditLogEvent`. It decodes into `[]myrasec.AuditLogEvent`. |
| `txt` | One line per event, followed by one indented line per changed field. An empty line separates two events. A missing value reads `(empty)`. A line break inside a value is written as `\n` or `\r` and a backslash as `\\`. |

What to know about the export:

- The API records the export in the audit log, as an event with the action `export`.
- The file is read into memory as a whole.
- A large export can take longer than the timeout of the HTTP client, which is 30 seconds by default. Set a client with a longer timeout with `SetHTTPClient` for such an export.
- The API sends the file while it reads the events. When it fails after the first part was sent, the file ends early and the function returns no error. A `json` file is incomplete then and fails to decode. The other formats do not show it, so prefer `json` when the file has to be complete.
- An export always reaches the API, with caching enabled as well: the SDK does not answer it from its response cache and does not keep the file in it.
