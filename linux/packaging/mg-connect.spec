Name:           mg-connect
Version:        0.1.5
Release:        1%{?dist}
Summary:        Connect your phone and computer over the local network
License:        GPL-3.0-or-later
URL:            https://github.com/mglabs36/mg-connect
Source0:        %{name}-%{version}.tar.gz

ExclusiveArch:  x86_64 aarch64
BuildRequires:  cmake ninja-build gcc-c++ golang desktop-file-utils libappstream-glib firewalld-filesystem
BuildRequires:  cmake(Qt6Core) cmake(Qt6Quick) cmake(Qt6QuickControls2) cmake(Qt6Widgets) cmake(Qt6DBus) cmake(Qt6Network) cmake(Qt6Svg) cmake(KF6GuiAddons)
Requires:       qt6-qtdeclarative%{?_isa} qt6-qtsvg%{?_isa} hicolor-icon-theme breeze-icon-theme avahi wireplumber firewalld-filesystem
Recommends:     spectacle libkscreen xdg-desktop-portal-kde upower

%global debug_package %{nil}

%description
Encrypted file transfers, clipboard sharing, phone notifications and remote
control between iPhone, Android and Linux devices on the same network.
No cloud service is involved.

%prep
%autosetup

%build
%cmake -S linux -G Ninja -DCMAKE_BUILD_TYPE=RelWithDebInfo
%cmake_build -- -k 0

%install
%cmake_install

%check
desktop-file-validate %{buildroot}%{_datadir}/applications/org.mgconnect.App.desktop
appstream-util validate-relax --nonet %{buildroot}%{_metainfodir}/org.mgconnect.App.metainfo.xml
(cd core && GOTOOLCHAIN=local go test ./mgc)

%files
%license LICENSE
%doc README.md README.en.md docs
%{_bindir}/mg-connect
%{_datadir}/applications/org.mgconnect.App.desktop
%{_metainfodir}/org.mgconnect.App.metainfo.xml
%dir %{_datadir}/kio
%dir %{_datadir}/kio/servicemenus
%attr(0755,root,root) %{_datadir}/kio/servicemenus/mg-connect-send.desktop
%{_prefix}/lib/firewalld/services/mg-connect.xml
%{_datadir}/icons/hicolor/*/apps/org.mgconnect.App*

%changelog
* Sat Jan 02 2027 MGLabs <mglabs36@users.noreply.github.com> - 0.1.5-1
- Common tasks in the app icon's right-click menu

* Fri Jan 01 2027 MGLabs <mglabs36@users.noreply.github.com> - 0.1.4-1
- Fewer background wakeups, more reliable folder sync

* Thu Dec 31 2026 MGLabs <mglabs36@users.noreply.github.com> - 0.1.3-1
- Tell the user when a new version is available

* Wed Dec 30 2026 MGLabs <mglabs36@users.noreply.github.com> - 0.1.1-1
- iPhone stays connected in the background

* Wed Dec 30 2026 MGLabs <mglabs36@users.noreply.github.com> - 0.1.0-1
- First development release
