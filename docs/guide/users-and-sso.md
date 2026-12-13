# Users and single sign-on

Archivr has local accounts, and single sign-on with any OpenID Connect (OIDC) provider.

## Roles

| Role | Can do |
| --- | --- |
| `user` | Use the archive: upload, sort, search, share, tag, favorite, make private folders, create personal access tokens. |
| `admin` | Everything a user can, plus manage accounts, mail intake, document types, text recognition and auto-filing settings, Paperless imports and Empty Trash. |

Admins get **no exception** for private folders. See [Private folders](./organizing#private).

## Local accounts

The first admin is created on first start, using `INIT_ADMIN_EMAIL` (default `admin@archivr.local`) and `INIT_PASSWORD`.

In **Admin**, admins can:

- add a user, with or without a password (at least 12 characters). Without one, the account signs in with SSO only
- change a user's name or role
- set a new password for a user
- delete a user

Safeguards:

- The last admin cannot be removed or demoted, and nobody can delete their own account.
- An account that owns private folders cannot be deleted until they are shared or removed.
- Sessions are checked against the user table on every request, so a removal or a role change takes effect on the next request.

::: warning INIT_PASSWORD
`INIT_PASSWORD` is applied on **every** start while it is set. It resets that account's password and role. Remove it once you can sign in.
:::

## Single sign-on (OIDC)

In **Admin → Sign-in**, enter the issuer, client ID and secret. The screen shows the **callback URL** to register with your identity provider. It looks like this:

```
https://archive.example.org/api/v1/auth/oidc/callback
```

Set [`PUBLIC_URL`](../configuration) so the callback URL is correct behind a proxy.

### Roles from groups

The role is set from the `groups` claim on **every** SSO sign-in. Members of the configured admin group get `admin`, and everyone else gets `user`.

::: danger Set the admin group first
Set the admin group **before** the first SSO sign-in. An admin who signs in through SSO without it is demoted to `user`.
:::

### Disable local login

**Disable local login** turns off passwords, so SSO is the only way in. It is only allowed while SSO is configured. Turn it on once SSO works, so you cannot lock yourself out.

### Signing out

When SSO is on, signing out also ends the provider session, if the provider advertises an end-session endpoint. Set `OIDC_LOGOUT_URL` when the provider does not advertise one, or to use a different one.

## Sign-in protection

Sign-in attempts are rate limited, per client address and per email, and a browser that has signed in before is recognised and counted on its own, so guessing from elsewhere cannot lock its owner out. See the [architecture security notes](../architecture#security-notes) and [`POST /auth/login`](../api#session) for the numbers.

Behind a proxy, set `TRUST_PROXY` so the real client address is used. See [Deployment](./deployment#reverse-proxy).
