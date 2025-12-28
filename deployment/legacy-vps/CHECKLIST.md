# Production Deployment Checklist

Use this checklist to ensure all steps are completed during deployment.

## Pre-Deployment

- [ ] Server provisioned (Ubuntu 20.04+ or similar)
- [ ] Domain name registered
- [ ] DNS A record pointing to server IP
- [ ] SSH access to server configured
- [ ] Root or sudo access available

## Server Preparation

- [ ] System updated (`apt update && apt upgrade`)
- [ ] Go 1.17+ installed
- [ ] GCC installed (build-essential)
- [ ] Nginx installed
- [ ] Certbot installed
- [ ] Application user created (`useradd -r -s /bin/bash -m -d /opt/seigo seigo`)
- [ ] Directory structure created (`/opt/seigo/{app,data,backups}`)

## GitHub OAuth Setup

- [ ] GitHub OAuth App created at https://github.com/settings/developers
- [ ] Application name set
- [ ] Homepage URL configured (`https://your-domain.com`)
- [ ] Callback URL configured (`https://your-domain.com/auth/callback`)
- [ ] Client ID copied
- [ ] Client Secret generated and copied

## Environment Configuration

- [ ] `.env` file created using `scripts/prepare-deploy.sh`
- [ ] `GITHUB_CLIENT_ID` set correctly
- [ ] `GITHUB_CLIENT_SECRET` set correctly
- [ ] `GITHUB_REDIRECT_URL` set correctly
- [ ] `SESSION_HMAC_KEY` generated (random 64-character hex)
- [ ] `.env` file permissions set to 600
- [ ] `.env` file ownership set to seigo user

## Application Build

- [ ] Repository cloned to `/opt/seigo/app`
- [ ] Application built successfully (`go build -o seigo ./cmd/app`)
- [ ] Binary is executable
- [ ] Test run completed successfully
- [ ] Data directory created with correct permissions

## Systemd Service

- [ ] Service file copied to `/etc/systemd/system/seigo.service`
- [ ] Service file paths verified
- [ ] Systemd daemon reloaded
- [ ] Service enabled (`systemctl enable seigo`)
- [ ] Service started (`systemctl start seigo`)
- [ ] Service status checked (active/running)
- [ ] Service logs reviewed (no errors)

## Nginx Configuration

- [ ] Nginx config copied to `/etc/nginx/sites-available/seigo`
- [ ] Domain name replaced in config
- [ ] Symlink created in sites-enabled
- [ ] Nginx configuration tested (`nginx -t`)
- [ ] Nginx reloaded (if test passed)
- [ ] HTTP access verified (redirects to HTTPS setup)

## SSL/TLS Setup

- [ ] Certbot run for domain (`certbot --nginx -d your-domain.com`)
- [ ] SSL certificate obtained successfully
- [ ] HTTPS access verified
- [ ] Certificate auto-renewal tested (`certbot renew --dry-run`)
- [ ] Auto-renewal timer active (`systemctl status certbot.timer`)

## Security Hardening

- [ ] UFW firewall enabled
- [ ] Firewall rules configured (SSH, HTTP, HTTPS)
- [ ] Fail2ban installed and configured
- [ ] Fail2ban service enabled and running
- [ ] SSH key-based authentication configured
- [ ] Password authentication disabled (optional but recommended)

## Database Backup

- [ ] Backup script created at `/opt/seigo/backup.sh`
- [ ] Backup script is executable
- [ ] Backup script tested manually
- [ ] Backup directory exists and is writable
- [ ] Cron job added for daily backups
- [ ] Backup retention policy configured (30 days default)
- [ ] Test backup created
- [ ] Test restore performed successfully

## Health Monitoring

- [ ] Health check script copied to server
- [ ] Health check script tested
- [ ] Cron job for health checks configured (optional)
- [ ] Email alerts configured (optional)
- [ ] Log rotation configured

## Application Verification

- [ ] Homepage loads correctly (`https://your-domain.com`)
- [ ] Login with GitHub works
- [ ] First admin user can log in
- [ ] Admin panel accessible
- [ ] Can create a test book
- [ ] Can create a test edition
- [ ] Can create a test errata item
- [ ] Public pages display correctly
- [ ] Export functions work (JSON, CSV, Markdown)

## Performance & Monitoring

- [ ] Page load times acceptable
- [ ] Static files served correctly
- [ ] Gzip compression working
- [ ] SSL grade checked (https://www.ssllabs.com/ssltest/)
- [ ] Response headers verified
- [ ] Memory usage checked
- [ ] CPU usage checked
- [ ] Disk space verified

## Documentation

- [ ] Production credentials documented (securely)
- [ ] Backup procedure documented
- [ ] Restore procedure documented
- [ ] Emergency contacts listed
- [ ] Monitoring dashboard access documented
- [ ] Domain renewal date noted

## Post-Deployment

- [ ] Admin users notified of go-live
- [ ] Users informed of new system
- [ ] Support channels established
- [ ] Monitoring dashboard checked daily (first week)
- [ ] Backup verification (first week)
- [ ] Performance metrics reviewed

## 24-Hour Check

- [ ] No errors in application logs
- [ ] No errors in nginx logs
- [ ] Service running continuously
- [ ] Memory usage stable
- [ ] Disk usage acceptable
- [ ] Backups completing successfully
- [ ] SSL certificate valid
- [ ] All features functional

## 7-Day Check

- [ ] Review all logs for patterns
- [ ] Check backup retention
- [ ] Verify auto-renewal timer works
- [ ] Review user feedback
- [ ] Performance optimization if needed
- [ ] Security audit completed

## Monthly Maintenance

- [ ] System packages updated
- [ ] Go dependencies updated
- [ ] Application updated (if new version)
- [ ] Backup storage reviewed
- [ ] Log files rotated/cleaned
- [ ] SSL certificate expiry checked
- [ ] Database optimized (VACUUM)
- [ ] Disk usage trend reviewed

## Emergency Contacts

| Role | Name | Contact |
|------|------|---------|
| System Admin | | |
| Database Admin | | |
| Application Developer | | |
| Domain Registrar Support | | |
| Hosting Provider Support | | |

## Important URLs

- Production URL: https://____________________
- GitHub OAuth App: https://github.com/settings/developers
- SSL Certificate Manager: https://certbot.eff.org/
- Server Provider Dashboard: ____________________
- Domain Registrar: ____________________
- Monitoring Dashboard: ____________________

## Credentials Locations

⚠️ **IMPORTANT**: Store credentials securely!

- [ ] `.env` file backed up securely
- [ ] GitHub OAuth credentials stored in password manager
- [ ] Server SSH keys stored securely
- [ ] Database backups encrypted (if containing sensitive data)
- [ ] SSL certificate backups stored
- [ ] Recovery procedures documented

## Rollback Plan

In case of critical issues:

1. [ ] Rollback procedure documented
2. [ ] Previous version binary backed up
3. [ ] Database backup available
4. [ ] Nginx config backup available
5. [ ] Service restart procedure documented
6. [ ] User notification template ready

## Notes

Use this space for deployment-specific notes:

```
Deployment Date: _______________
Deployed By: _______________
Server IP: _______________
Domain: _______________
Go Version: _______________
Initial Database Size: _______________

Notes:
-
-
-
```

---

**Deployment Status**: ⬜ Not Started | 🔄 In Progress | ✅ Complete

Last Updated: _______________
