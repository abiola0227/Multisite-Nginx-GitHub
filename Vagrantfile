Vagrant.configure("2") do |config|
    config.vm.box = "ubuntu/jammy64"

      config.vm.network "private_network", ip: "192.168.56.10"

        config.vm.synced_folder "./static-sites", "/var/www/static-sites"

          config.vm.provision "shell", path: "provisioning/provision.sh"
end

