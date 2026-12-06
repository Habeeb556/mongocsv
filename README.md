# mongocsv

A page in the browser that runs a MongoDB query and hands back a CSV. It is for
the colleague who needs the numbers, not the terminal: they pick a saved
connection, pick or paste a JavaScript snippet, press **Run**, and get a
download.

It does exactly what you do on the server today:

```bash
mongosh "mongodb://testuser:testpass@localhost:27018/?authSource=admin" --quiet extract.js > data_236_1980_dec.csv
```

…except the script lives in the page, the connection is saved once, and the CSV
comes out of a button. One static Go binary serves the UI, runs `mongosh` as a
child process, and converts the rows to CSV.

---

## Requirements

- Linux (RHEL, Rocky Linux, AlmaLinux, Oracle Linux 8/9, Fedora) or any OS with
  a Go toolchain for a source build
- `mongosh` on the same host — the tool drives the real thing
- Nothing else: no Node, no Python, no driver, no CPAN

```bash
# if mongosh is not installed yet (MongoDB's own repository)
sudo dnf install -y https://repo.mongodb.org/yum/redhat/9/mongodb-org/8.0/x86_64/RPMS/mongodb-mongosh-2.2.12.x86_64.rpm
mongosh --version
```

---

## Install

```bash
curl -fLO https://github.com/Habeeb556/mongocsv/releases/latest/download/mongocsv-0.1.0-1.el9.x86_64.rpm
sudo dnf -y install ./mongocsv-0.1.0-1.el9.x86_64.rpm
```

The package installs:

| Path | What |
| --- | --- |
| `/usr/bin/mongocsv` | the program (static, no dependencies) |
| `/usr/lib/systemd/system/mongocsv.service` | the service, listening on `127.0.0.1:8787` |
| `/var/lib/mongocsv` | connections, scripts, run history, CSVs (owned by `mongocsv`) |
| `/usr/share/applications/mongocsv.desktop` | an entry for a desktop install |

It creates the system account `mongocsv` and does not start the service.

```bash
mongocsv --version
sudo systemctl enable --now mongocsv
systemctl status mongocsv
```

The service runs as `mongocsv`, so it must be able to start `mongosh`, and the
MongoDB login must be allowed from this host.

### Opening it

On a workstation, run it as yourself — it opens the browser:

```bash
mongocsv
```

On a server, keep it on loopback and tunnel to it from your machine:

```bash
ssh -N -L 8787:127.0.0.1:8787 root@dbserver
# then http://127.0.0.1:8787 on your own computer
```

For the whole LAN, give it a password first — it refuses a non-loopback address
without one:

```bash
sudo systemctl edit mongocsv
```

```ini
[Service]
Environment=MONGOCSV_TOKEN=change-me
ExecStart=
ExecStart=/usr/bin/mongocsv gui --bind 0.0.0.0 --port 8787 --open=false
```

```bash
sudo systemctl restart mongocsv
```

The browser then asks for a user name (anything) and that password.

---

## First query

1. **Connection** → fill *Name*, *Host*, *Port*, *Database*, *Auth database*,
   *User* and *Password*, then **Save**. *Test* proves the login works.
   Leave the password field empty when editing later — it keeps the saved one.
2. **Script** → name it, paste the JavaScript, **Save script**.
3. **Run and make the CSV**. The table shows the first 200 rows; **Download CSV**
   has all of them.

The script is the same `mongosh` code as always, plus one function:

```javascript
// everything a find() returns, as rows
const rows = db.getCollection("orders")
  .find({ status: "paid" }, { _id: 0, customer: 1, total: 1, created_at: 1 })
  .limit(5000)
  .toArray();

emit(rows);
```

`emit()` also takes a cursor directly, so `emit(db.orders.find({}))` works too.

For a large result, one row at a time:

```javascript
db.getCollection("orders").find({}).forEach(function (doc) {
  emitRow({ customer: doc.customer.name, total: doc.total });
});
```

A value you build by hand:

```javascript
emit([{ month: "2026-01", orders: 412, revenue: 91020.5 }]);
```

Anything the script `print()`s shows up under **Script output**, next to the CSV,
so a diagnostic run does not spoil the file.

If the script never calls `emit()` but prints a JSON array (or one JSON object
per line), that is used as the rows. If it prints plain text, each line becomes
one row of a column called `output` — and the page says so.

### What the CSV looks like

- one column per field, in the order the script produced them;
- nested documents flatten to dotted columns: `customer.name`, `customer.city`;
- arrays and anything else structured stay in one cell as JSON;
- `ObjectId` becomes its hex string, `Decimal128`/`Long` their number, dates
  ISO 8601 in UTC (`2026-01-02T03:04:05.000Z`);
- **Excel-friendly** (on by default) writes a UTF-8 BOM so Excel gets accented
  text right. Turn it off if a script imports the file and chokes on the BOM.

---

## The command line

Same engine, no browser:

```bash
mongocsv run --connection Reporting --script extract.js --out data_236_1980_dec.csv
mongocsv run --connection Reporting --code 'emit(db.orders.find({}).limit(10).toArray());'
mongocsv run --connection Reporting --script extract.js > data.csv
```

`--connection` takes the name or the id from the UI. Without `--out` the CSV
goes to stdout and the row count to stderr.

---

## Configuration

| Setting | Default | Where |
| --- | --- | --- |
| config file | `$XDG_CONFIG_HOME/mongocsv/config.json` (`~/.config/mongocsv/`) | `MONGOCSV_HOME`, `--config` |
| `mongosh_bin` | `mongosh` | `config.json` |
| `timeout_seconds` | `300` | `config.json` |
| port and bind | `127.0.0.1:8787` | `--bind`, `--port` |
| password | none | `--token` or `MONGOCSV_TOKEN` |

`config.json` holds the saved connections **including their passwords**, in a
`0600` file, and the saved scripts. The service's copy is
`/var/lib/mongocsv/config.json`, owned by `mongocsv`. The run history and the
CSVs are in `/var/lib/mongocsv/runs/`; the last 50 runs are kept, the CSV of
older ones is deleted.

Connections are strings the way they are typed in the URI: host, port, database
(`/sales`), `authSource`, user, password and any extra options
(`tls=true&replicaSet=rs0`). The password is percent-encoded for you.

---

## Security

- The UI listens on `127.0.0.1` unless you say otherwise, and the tool refuses a
  non-loopback address without a password.
- With a password set, every request needs it (HTTP Basic). One user name, one
  password, no accounts.
- A POST from another origin is refused, so a page the user happens to have open
  cannot fire a query at this port.
- One query runs at a time. Each run is killed when `timeout_seconds` expires.
- The script runs in `mongosh` with **read and write** rights of the login you
  gave it. Give the tool a read-only MongoDB user: it is a reporting tool, and
  a saved script is code.
- The password is passed to `mongosh` in its command line, as your own command
  already does, so it is visible to `ps` on this host for the length of a run.
  A dedicated, read-only account is the honest mitigation.

---

## Build it yourself

Needs Go 1.21 or newer and, for the RPM, `rpm-build`.

```bash
git clone https://github.com/Habeeb556/mongocsv.git
cd mongocsv
go test ./...                     # unit and end-to-end tests, no MongoDB needed
go build -o mongocsv ./cmd/mongocsv
./mongocsv                        # http://127.0.0.1:8787

sudo dnf install -y rpm-build tar gzip
packaging/build-rpm.sh            # -> rpmbuild/RPMS/x86_64/mongocsv-0.1.0-1.*.rpm
```

`packaging/build-rpm.sh` builds the static Linux binary first; give it
`MONGOCSV_BIN=/path/to/binary` to package one that already exists. The spec is
the source of truth for the version, and CI builds the same package — with a
smoke test that installs it, starts the UI and asks it for its state — on every
push, then attaches the RPM to a release when a `v*` tag is pushed.

---

## Troubleshooting

**"mongosh is not installed or not on PATH"** — the service account cannot see
the binary. Check `sudo -u mongocsv mongosh --version`, or set an absolute path
in `mongosh_bin`.

**Authentication failed** — the login has to be valid *from this host*, and
`authSource` must be the database the user was created in (`admin` is the
default here, which is what `?authSource=admin` in your own command means).

**"mongosh was still running when the time limit ran out"** — the query is
slower than `timeout_seconds`. Add `.limit()` or a date filter to the script, or
raise the timeout in `config.json` and restart the service.

**Excel shows Ã© instead of é** — leave *Excel-friendly* ticked.

**Nothing in the CSV but the header** — the script returned no rows. If it only
printed messages, look at **Script output**; use `emit()` to hand rows over.

**The page does not load** — `systemctl status mongocsv`,
`journalctl -u mongocsv -n 30 --no-pager`, and check whether something else owns
port 8787.

---

## Licence

MIT — see [LICENSE](LICENSE).
