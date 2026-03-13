ALTER TABLE `software_packages`
ADD UNIQUE KEY `uniq_pkg_name_version_arch_os` (`name`,`version`,`arch`,`os`);