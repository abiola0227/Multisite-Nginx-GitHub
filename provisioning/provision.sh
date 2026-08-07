#!/usr/bin/env bash

# Update package list
apt-get update -y

# Install Nginx
apt-get install -y nginx

# Create site directories (in case synced folders aren't yet)
mkdir -p /var/www/static-sites/site1/public
mkdir -p /var/www/static-sites/site2/public
mkdir -p /var/www/static-sites/site3/public

# Create Nginx config for site 1
cat <<EOF > /etc/nginx/sites-available/site1.conf
server {
    listen 80;
    server_name site1.local; 

    root /var/www/static-sites/site1/public;
    index index.html;

    location / {
        try_files \$uri \$uri/ =404;
    }
}
EOF

# Create Nginx config for site 2
cat <<EOF > /etc/nginx/sites-available/site2.conf
server {
    listen 80;
    server_name site2.local; 

    root /var/www/static-sites/site2/public;
    index index.html;

    location / {
        try_files \$uri \$uri/ =404;
    }
}
EOF

# Create Nginx config for site 3
cat <<EOF > /etc/nginx/sites-available/site3.conf
server {
    listen 80;
    server_name site3.local; 

    root /var/www/static-sites/site3/public;
    index index.html;

    location / {
        try_files \$uri \$uri/ =404;
    }
}
EOF

# Enable both sites
ln -sf /etc/nginx/sites-available/site1.conf /etc/nginx/sites-enabled/
ln -sf /etc/nginx/sites-available/site2.conf /etc/nginx/sites-enabled/
ln -sf /etc/nginx/sites-available/site3.conf /etc/nginx/sites-enabled/

# Remove default site
rm -f /etc/nginx/sites-enabled/default

# Restart Nginx
systemctl restart nginx

