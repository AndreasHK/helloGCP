# Use official Caddy image (includes caddy binary)
FROM caddy:2.8

# Copy Caddy config
COPY Caddyfile /etc/caddy/Caddyfile

# Copy static site content
COPY ./site /usr/share/caddy

# Expose port 8080
EXPOSE 8080

