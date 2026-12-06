Name:           mongocsv
Version:        0.1.0
Release:        1%{?dist}
Summary:        Run a mongosh script in a browser and download the result as CSV

License:        MIT
URL:            https://github.com/Habeeb556/mongocsv
Source0:        %{name}-%{version}.tar.gz
# The static binary, built by packaging/build-rpm.sh (or by CI) and handed to
# rpmbuild as a source. That keeps a Go toolchain off the build host.
Source1:        %{name}-bin

%global debug_package %{nil}

# A static Go binary, so rpm finds no libraries to depend on; everything it
# needs is stated here instead.
AutoReq:        no
Requires:       shadow-utils
Requires(post): systemd
Requires(preun): systemd
Requires(postun): systemd
# dnf installs this when the MongoDB repository is enabled. Without it the tool
# starts and says what is missing, instead of the package refusing to install.
Suggests:       mongodb-mongosh

%description
mongocsv gives a non-technical colleague a page in their browser where they pick
a saved connection, paste or pick a JavaScript snippet and press one button. The
snippet runs through the real mongosh on this server, exactly like

  mongosh "mongodb://user:pass@host:port/?authSource=admin" --quiet query.js

and the rows it collects are handed back as a CSV download, plus a preview table
and a history of the last 50 runs.

The server listens on 127.0.0.1:8787 by default. The UI is plain HTML, comes
from the binary itself, and needs no Node, no Python and no database driver.

%prep
%autosetup -n %{name}-%{version}

%build
# nothing to build: the binary is Source1

%install
install -d %{buildroot}%{_bindir}
install -m 0755 %{SOURCE1} %{buildroot}%{_bindir}/mongocsv

install -d %{buildroot}%{_unitdir}
install -m 0644 packaging/mongocsv.service %{buildroot}%{_unitdir}/mongocsv.service

install -d %{buildroot}%{_datadir}/applications
install -m 0644 packaging/mongocsv.desktop %{buildroot}%{_datadir}/applications/mongocsv.desktop

install -d %{buildroot}%{_datadir}/icons/hicolor/scalable/apps
install -m 0644 packaging/mongocsv.svg %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/mongocsv.svg

install -d -m 0750 %{buildroot}%{_localstatedir}/lib/mongocsv

%pre
getent group mongocsv >/dev/null || groupadd -r mongocsv
getent passwd mongocsv >/dev/null || useradd -r -g mongocsv \
    -d %{_localstatedir}/lib/mongocsv -s /sbin/nologin \
    -c "mongocsv web UI" mongocsv
exit 0

%post
systemctl daemon-reload >/dev/null 2>&1 || :
exit 0

%preun
if [ "${1:-0}" -eq 0 ]; then
    systemctl --no-reload disable --now mongocsv.service >/dev/null 2>&1 || :
fi
exit 0

%postun
systemctl daemon-reload >/dev/null 2>&1 || :
exit 0

%files
%license LICENSE
%doc README.md
%{_bindir}/mongocsv
%{_unitdir}/mongocsv.service
%{_datadir}/applications/mongocsv.desktop
%{_datadir}/icons/hicolor/scalable/apps/mongocsv.svg
%dir %attr(0750,mongocsv,mongocsv) %{_localstatedir}/lib/mongocsv

%changelog
* Sun Dec 06 2026 Ahmed Habeeb <ahmed@localhost> - 0.1.0-1
- First package: the browser UI, saved connections and scripts, the run history,
  the CSV download, a hardened systemd unit and a desktop entry.
