Name:           perpane
Version:        0.1.0
Release:        11%{?dist}
Summary:        Per-display wallpaper manager for GNOME
License:        MIT
Source0:        perpane
Source1:        perpane.desktop
Source2:        perpane.svg
Source3:        LICENSE
Requires:       gtk4
Requires:       dconf
Requires:       /usr/bin/gsettings
Recommends:     /usr/bin/magick
Requires:       gsettings-desktop-schemas

%global debug_package %{nil}

%description
Choose, preview and compose individual wallpapers for GNOME displays.

%install
install -Dm755 %{SOURCE0} %{buildroot}%{_bindir}/perpane
install -Dm644 %{SOURCE1} %{buildroot}%{_datadir}/applications/perpane.desktop
install -Dm644 %{SOURCE2} %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/perpane.svg

install -Dm644 %{SOURCE3} %{buildroot}%{_licensedir}/%{name}/LICENSE

%files
%license %{_licensedir}/%{name}/LICENSE
%{_bindir}/perpane
%{_datadir}/applications/perpane.desktop
%{_datadir}/icons/hicolor/scalable/apps/perpane.svg

%changelog
* Mon Dec 28 2026 Perpane - 0.1.0-11
- Add panorama groups, appearance profiles and wallpaper restoration.
- Include the MIT license.

* Mon Dec 28 2026 Perpane - 0.1.0-10
- Redesign the app icon in the GNOME Adwaita style.

* Mon Dec 28 2026 Perpane - 0.1.0-9
- Consolidate fit options and simplify wallpaper composition.

* Mon Dec 28 2026 Perpane - 0.1.0-8
- Remove duplicate monitor tooltips.

* Mon Dec 28 2026 Perpane - 0.1.0-7
- Align the image picker and fit slider and add a window border.

* Mon Dec 28 2026 Perpane - 0.1.0-6
- Show the selected fit description below the slider.

* Mon Dec 28 2026 Perpane - 0.1.0-5
- Keep fit labels stable and explain each mode on hover.

* Mon Dec 28 2026 Perpane - 0.1.0-4
- Defer initial display detection until after the view is mounted.

* Mon Dec 28 2026 Perpane - 0.1.0-3
- Round all four window corners and disable the window shadow.

* Mon Dec 28 2026 Perpane - 0.1.0-2
- Switch to native MyGo UI and custom window controls.

* Mon Dec 28 2026 Perpane - 0.1.0-1
- Initial GNOME wallpaper manager package.
