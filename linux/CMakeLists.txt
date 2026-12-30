cmake_minimum_required(VERSION 3.22)
project(mg-connect VERSION 0.1.0 LANGUAGES C CXX)
set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_AUTOMOC ON)
include(GNUInstallDirs)
find_package(Qt6 6.6 REQUIRED COMPONENTS Core Gui Widgets Qml Quick QuickControls2 DBus Network Svg)
find_package(KF6GuiAddons REQUIRED)
find_program(GO go REQUIRED)
qt_standard_project_setup(REQUIRES 6.6)
qt_policy(SET QTP0001 NEW)
# Theme tekil nesnesi alt klasördeki dosyalardan da görünsün
if(QT_KNOWN_POLICY_QTP0004)
  qt_policy(SET QTP0004 NEW)
endif()

# Ortak çekirdek statik kitaplık olarak derlenir ve uygulamaya gömülür
set(CORE_DIR "${CMAKE_CURRENT_SOURCE_DIR}/../core")
set(CORE_LIB "${CMAKE_CURRENT_BINARY_DIR}/core/libmgc.a")
file(GLOB CORE_SRC CONFIGURE_DEPENDS "${CORE_DIR}/mgc/*.go" "${CORE_DIR}/capi/*.go")
add_custom_command(OUTPUT "${CORE_LIB}" "${CMAKE_CURRENT_BINARY_DIR}/core/libmgc.h"
  COMMAND ${CMAKE_COMMAND} -E env CGO_ENABLED=1 GOFLAGS=-mod=mod GOTOOLCHAIN=local "${GO}" build -trimpath -buildvcs=false "-ldflags=-s -w" -buildmode=c-archive -o "${CORE_LIB}" ./capi
  WORKING_DIRECTORY "${CORE_DIR}" DEPENDS ${CORE_SRC} "${CORE_DIR}/go.mod" VERBATIM)
add_custom_target(core DEPENDS "${CORE_LIB}")

qt_add_executable(mg-connect src/main.cpp src/backend.cpp src/backend.h src/host.cpp src/host.h src/avahi.cpp src/avahi.h src/portal.cpp src/portal.h src/notifier.cpp src/notifier.h)
add_dependencies(mg-connect core)
file(GLOB ICONS RELATIVE "${CMAKE_CURRENT_SOURCE_DIR}" CONFIGURE_DEPENDS data/ico/*.svg)
set_source_files_properties(qml/Theme.qml PROPERTIES QT_QML_SINGLETON_TYPE TRUE)
qt_add_qml_module(mg-connect URI MGConnect VERSION 1.0 NO_PLUGIN
  QML_FILES qml/Main.qml qml/Theme.qml qml/Card.qml qml/Btn.qml qml/Ico.qml qml/Toggle.qml qml/Field.qml qml/Pulse.qml qml/Bar.qml qml/Sheet.qml qml/OsBadge.qml
    qml/HomePage.qml qml/DevicePage.qml qml/TransfersPage.qml qml/SettingsPage.qml qml/TransferRow.qml qml/PromptSheet.qml qml/QrSheet.qml qml/SendSheet.qml qml/CameraWindow.qml qml/PageTitle.qml
  RESOURCES data/logo.svg ${ICONS})
target_include_directories(mg-connect PRIVATE "${CMAKE_CURRENT_BINARY_DIR}/core")
target_compile_definitions(mg-connect PRIVATE MGC_VERSION="${PROJECT_VERSION}")
target_compile_options(mg-connect PRIVATE -Wall -Wextra)
target_link_libraries(mg-connect PRIVATE "${CORE_LIB}" Qt6::Core Qt6::Gui Qt6::Widgets Qt6::Qml Qt6::Quick Qt6::QuickControls2 Qt6::DBus Qt6::Network Qt6::Svg KF6::GuiAddons pthread resolv)

install(TARGETS mg-connect RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(FILES data/org.mgconnect.App.desktop DESTINATION ${CMAKE_INSTALL_DATADIR}/applications)
install(FILES data/org.mgconnect.App.metainfo.xml DESTINATION ${CMAKE_INSTALL_DATADIR}/metainfo)
install(FILES data/mg-connect-send.desktop DESTINATION ${CMAKE_INSTALL_DATADIR}/kio/servicemenus)
install(FILES data/mg-connect.xml DESTINATION ${CMAKE_INSTALL_PREFIX}/lib/firewalld/services)
install(DIRECTORY data/icons/hicolor DESTINATION ${CMAKE_INSTALL_DATADIR}/icons)
