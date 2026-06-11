# OpenWrt Makefile for LAN Scanner

include $(TOPDIR)/rules.mk

PKG_NAME:=lanscan
PKG_VERSION:=1.0.0
PKG_RELEASE:=1
PKG_LICENSE:=MIT
PKG_MAINTAINER:=Your Name <your@email.com>

PKG_SOURCE_PROTO:=git
PKG_SOURCE_URL:=https://github.com/yourusername/lanscan.git
PKG_SOURCE_VERSION:=v$(PKG_VERSION)

PKG_BUILD_DEPENDS:=

include $(INCLUDE_DIR)/package.mk

define Package/lanscan
  SECTION:=net
  CATEGORY:=Network
  TITLE:=LAN Scanner
  URL:=https://github.com/yourusername/lanscan
  DEPENDS:=
endef

define Package/lanscan/description
  A fast LAN network scanner with web interface for OpenWrt.
  Features:
  - Network device discovery
  - Real-time monitoring
  - Web-based management
  - Device vendor identification
endef

define Package/lanscan/conffiles
/etc/lanscan/config.json
/etc/lanscan/aliases.json
endef

define Build/Compile
	$(call Build/Compile/Default)
	$(GOOS) $(GOARCH) go build -ldflags '-s -w' -o $(PKG_BUILD_DIR)/lanscan
endef

define Package/lanscan/install
	$(INSTALL_DIR) $(1)/usr/bin
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/lanscan $(1)/usr/bin/
	
	$(INSTALL_DIR) $(1)/etc/lanscan
	$(INSTALL_DATA) ./files/config.json $(1)/etc/lanscan/
	
	$(INSTALL_DIR) $(1)/www/lanscan
	$(CP) ./web/* $(1)/www/lanscan/
	
	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/lanscan.init $(1)/etc/init.d/lanscan
endef

$(eval $(call BuildPackage,lanscan))
