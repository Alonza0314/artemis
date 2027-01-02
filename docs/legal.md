# Terms of service, privacy policy and copyright notice

The site has three legal pages, open to visitors and members alike (no sign-in, no sidebar):

| Page | Path |
| - | - |
| 使用者條款 Terms of Service | `/terms` |
| 隱私權政策 Privacy Policy | `/privacy` |
| 著作權聲明 Copyright Notice | `/copyright` |

They are linked from the sign-in and register pages (footer), the register form, the acceptance dialog and **設定 → 帳號 → 服務條款**.

The texts are drafts written for this site (Taiwan law: 個人資料保護法, 著作權法, Taipei District Court). **Have them checked by a lawyer before charging money or running ads.**

## Who runs the site

`backend.legal` in the config fills the placeholders of the texts:

```yaml
backend:
  legal:
    operator: ""        # person or company; empty: the site name (書月閣 / Artemis)
    contactEmail: ""    # privacy requests and copyright notices
```

With no `contactEmail` the pages say 「本站公告的聯絡方式」; set one before going live. `GET /api/legal` (public, answers during the [maintenance lock](./maintenance.md)) returns `{version, operator, contactEmail}`.

## Agreeing to the terms

- **Registering** needs `acceptTerms: true` (the register form's checkbox); otherwise `400 TERMS_NOT_ACCEPTED` and no account is created. The account records the accepted version and time (`termsVersion`, `termsAcceptedAt`; `User.termsVersion` in the API).
- **New terms.** `version` is the effective date of the current terms of service and privacy policy. A signed-in member whose `termsVersion` differs (new terms, an account from before the legal pages, the seeded manager) gets a dialog that covers the app: 同意並繼續 calls `POST /api/me/terms {version}`; 登出 signs them out. A version other than the current one is `409 TERMS_OUTDATED` (the page showed older terms and reloads them).
- The dialog is the frontend's; the API does not refuse members who have not accepted yet.

## Changing the texts

The texts are in `web/frontend/src/legal/` (`zh-TW.ts`, `en.ts`: sections of paragraphs and lists, with `{site}`, `{operator}` and `{contact}` placeholders). They are long prose, so they are not in the UI dictionaries; the Traditional Chinese version prevails, the English one says so.

- A typo or a clarification: edit the texts.
- A change members must agree to again (new data collected, paid features, new rules): edit the texts **and** set `TermsVersion` in `web/backend/internal/processor/legal.go` to the new effective date. Every member is asked to accept on their next visit.

The copyright notice has no acceptance of its own: it explains the rules the terms of service already contain.
