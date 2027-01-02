# Configuration

Settings come from environment variables, read from `.env`. [`.env.example`](../.env.example) lists them all with the values for development. On a [self-hosted](self-hosting.md) server, `deploy/compose.yml` sets most of them, and its `.env` only holds what changes between servers.

The platform's name, logo, limits and mail server are not here: the superadmin sets them [in the panel](administration.md#superadmin).

## Main variables

| Variable | What it is |
| --- | --- |
| `APP_KEY` | Encrypts secrets and signs codes. Changing it makes the saved mail password and authenticators unreadable, and voids pending codes |
| `APP_ENV` | `production` makes the session cookie HTTPS only |
| `APP_URL` | The public address, used in e-mail links |
| `TRUSTED_PROXIES` | The proxy's addresses, or `*` when only the proxy can reach the app. Without it every visitor has the proxy's IP, and one can lock the others' logins |
| `SETUP_TOKEN` | Opens `/setup?token=...` until the install is finished. Empty keeps it closed |
| `DATABASE_URL` | Postgres |
| `REVERB_*` | The WebSocket server, as the app sees it |
| `VITE_REVERB_*` | The same, as the browser sees it. Read when the assets are built, so changing it takes a new `npm run build` |
| `MAIL_*` | The mail server used until one is saved in the panel |
| `AWS_*` | File storage |

## E-mail

`MAIL_MAILER=smtp` is the app's own mailer. With a user and password, it only sends through a server that offers STARTTLS. In development it delivers to Mailpit.

A server saved in the superadmin's panel takes the place of the one in `.env`. To go back:

```bash
laravel mail:reset
```

## Google login

1. Create an OAuth client in the Google Cloud console.
2. Register `https://<your domain>/auth/google/callback` as its redirect URI.
3. Set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.

The button only shows when both are set.

## Files on AWS S3

Attachments, photos and the logo live in a private bucket. The code doesn't know whether it is RustFS or AWS: only the variables and the bucket's settings change. [Architecture](architecture.md#files) explains how files move.

The compose file of the self-hosted server always uses its own RustFS, so this is for deployments of your own.

1. **Variables:** leave `AWS_ENDPOINT` empty and turn path-style off.

   ```ini
   FILESYSTEM_DISK=s3
   AWS_ENDPOINT=
   AWS_USE_PATH_STYLE_ENDPOINT=false
   AWS_BUCKET=pauta-producao
   AWS_DEFAULT_REGION=sa-east-1
   # Leave the keys out on EC2/ECS: the instance role's credentials are found on their own.
   AWS_ACCESS_KEY_ID=
   AWS_SECRET_ACCESS_KEY=
   ```

2. **Bucket:** use one only for Pauta, block all public access and turn versioning on.
3. **CORS:** the browser's `PUT` comes from the app's origin.

   ```json
   [
       {
           "AllowedOrigins": ["https://pauta.example.com"],
           "AllowedMethods": ["PUT"],
           "AllowedHeaders": ["*"],
           "MaxAgeSeconds": 3000
       }
   ]
   ```

4. **IAM policy** for the app's role or user. `s3:ListBucket` makes S3 answer 404, not 403, when the app looks for a file that isn't there.

   ```json
   {
       "Version": "2012-10-17",
       "Statement": [
           {
               "Effect": "Allow",
               "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
               "Resource": [
                   "arn:aws:s3:::pauta-producao/workspaces/*",
                   "arn:aws:s3:::pauta-producao/avatars/*",
                   "arn:aws:s3:::pauta-producao/platform/*"
               ]
           },
           {
               "Effect": "Allow",
               "Action": "s3:ListBucket",
               "Resource": "arn:aws:s3:::pauta-producao"
           }
       ]
   }
   ```

## Processes

A deployment of your own needs four processes, all from the same binary:

| Command | Without it |
| --- | --- |
| `./app` | No site |
| `./app queue:work --queue=broadcasts,default --concurrency=8 --sleep=1` | No e-mails, so nobody finishes a login that needs a code, and new messages only show after a reload |
| `./app reverb:start` | New messages only show after a reload |
| `./app schedule:work` | No mention digests, and abandoned uploads pile up |

Set `BROADCAST_QUEUE=broadcasts` too: new messages then go ahead of the e-mails waiting in the queue.

`schedule:run` every minute does the same as `schedule:work`. Run `./app migrate --force` before each new version starts.
