import type { LegalContent } from './types'

// A translation for convenience; where it differs from the Traditional
// Chinese version (./zh-TW.ts), the Chinese version prevails.
const en: LegalContent = {
  noContact: 'the contact details announced on the site',
  contactEmail: 'email at {email}',
  documents: {
    terms: {
      title: 'Terms of Service',
      summary: 'Welcome to {site}. {site} is run by {operator} and is a platform where members write and read novels. By registering or using the service you confirm that you have read, understood and agree to these terms and the Privacy Policy; if you do not agree, please do not use the service. This English text is a translation: where it differs from the Traditional Chinese version, the Chinese version prevails.',
      sections: [
        {
          heading: '1. The service',
          body: [
            '{site} offers writing tools (novels, manuscripts, notes, characters, outlines, history and an AI writing assistant), reading features (explore, reading, bookshelves, reading progress) and community features such as comments, ratings, levels and rankings.',
            'You need an account to use the service. We may add, change or stop features; major changes are announced on the site in advance.',
          ],
        },
        {
          heading: '2. Your account',
          body: [
            { list: [
              'Give accurate information when you register and do not impersonate anyone. As a rule, each member holds one account.',
              'Keep your password and AI access tokens safe: everything done with your account or tokens counts as done by you. If your account is compromised, change your password, use "Sign out of every device" and tell us right away.',
              'Users under 18 may only use the service after a parent or guardian has read and agreed to these terms.',
              'Accounts may not be transferred, lent or sold.',
            ] },
          ],
        },
        {
          heading: '3. Rules of use',
          body: [
            'When using the service you must not:',
            { list: [
              'post content that infringes anyone\'s copyright, trademarks, privacy, likeness or reputation, or plagiarize other works;',
              'post content that breaks the law of the Republic of China (Taiwan), including sexual content involving minors and content inciting violence or crime;',
              'harass, threaten, discriminate against or attack other members, or publish their personal data;',
              'post advertising, spam or scams, or inflate comments, ratings, reads or rankings by improper means;',
              'impersonate another person or our staff;',
              'scrape the site\'s content in bulk, or try to break, disrupt or disable the service or its security.',
            ] },
            'If you break these rules we may remove the content without notice and, depending on the case, suspend or disable the account.',
          ],
        },
        {
          heading: '4. Your content',
          body: [
            'The copyright in the novels, chapters, comments and other content you post ("your content") stays with you or the original rights holder.',
            'To provide the service, you grant {operator} a worldwide, non-exclusive, royalty-free license to store, back up, reproduce and format your content, to make it available to members on the site, and to use the titles, synopses and covers of your novels in the site\'s recommendations, rankings and promotion. This license is limited to what providing and promoting the service needs; it does not cover publishing, selling or licensing your work elsewhere.',
            'The license ends when you delete the novel or chapter, except for copies in backups, which are deleted as the backups rotate.',
            'You confirm that you hold the rights needed for your content and that it infringes no one\'s rights. See the Copyright Notice for details.',
          ],
        },
        {
          heading: '5. Review and publishing',
          body: [
            'Chapters become public only after our reviewers approve them. Review keeps the platform orderly; it does not mean we guarantee or endorse the accuracy or legality of the content.',
            'We may reject, unlist or hide content that breaks these terms or the law, or that a rights holder reports, and we will tell the author why where we can.',
          ],
        },
        {
          heading: '6. The AI writing assistant',
          body: [
            'Authors can create AI access tokens so AI tools can help inside their own novels. Every change the AI makes is recorded in the novel\'s history and can be undone by the author at any time.',
            'The author decides whether to use what the AI writes, checks it and is responsible for what they publish.',
          ],
        },
        {
          heading: '7. Paid services',
          body: [
            'The service is currently free. If we add paid features (such as paid chapters, tips or memberships), we will publish their terms separately and state prices and rules clearly before you pay.',
          ],
        },
        {
          heading: '8. Changes, maintenance and interruptions',
          body: [
            'To update or maintain the system we may lock the platform after announcing it; nothing can be done while it is locked. The service may also be interrupted by natural disasters, power or network failures or other events beyond our control.',
            'We back up data regularly, but authors should still keep their own copies of important work.',
          ],
        },
        {
          heading: '9. Suspension and termination',
          body: [
            'You may stop using the service at any time and ask for your account to be deleted through {contact}.',
            'If you break these terms or the law we may suspend or disable your account. While an account is disabled, its novels and public information are hidden from the site.',
          ],
        },
        {
          heading: '10. Disclaimer and limitation of liability',
          body: [
            'The service is provided as is. Content posted by members is the responsibility of whoever posted it and does not represent the views of {operator}.',
            'To the extent the law allows, {operator} is not liable for indirect damages, data loss or lost profits arising from the use of, or inability to use, the service, except for damage caused by the intent or gross negligence of {operator}.',
          ],
        },
        {
          heading: '11. Changes to these terms',
          body: [
            'We may change these terms or the Privacy Policy; the new version is published on this page with a new effective date. After a major change you will be asked to agree again the next time you use the service. If you do not agree, stop using the service; you may ask for your account to be deleted.',
          ],
        },
        {
          heading: '12. Governing law and jurisdiction',
          body: [
            'These terms are governed by the law of the Republic of China (Taiwan). Disputes about these terms or the service are submitted to the Taiwan Taipei District Court as the court of first instance.',
          ],
        },
        {
          heading: '13. Contact',
          body: [
            'For questions about these terms, contact us through {contact}.',
          ],
        },
      ],
    },

    privacy: {
      title: 'Privacy Policy',
      summary: '{operator} ("we") respects your privacy and collects, processes and uses personal data under the Personal Data Protection Act of the Republic of China (Taiwan). This policy explains what we collect on {site}, why, and your rights. This English text is a translation: where it differs from the Traditional Chinese version, the Chinese version prevails.',
      sections: [
        {
          heading: '1. What we collect',
          body: [
            { list: [
              'Account data: username, display name, password (only a hash is stored; we cannot see your password), when you registered, and which version of the terms you accepted and when.',
              'Author data: the author name, bio and other details you fill in after turning on the author area.',
              'Your writing: novels, manuscripts, notes, characters, outlines, covers and their history (including changes made by the AI writing assistant).',
              'Reading and community data: reading progress, chapters read, bookshelves and groups, comments, ratings, levels and moonlight points.',
              'Usage: the kinds of pages you visit, time spent, and on which days you visited, read or wrote.',
              'Technical logs: the IP address of sign-ins and registrations is written to the server logs, for security and to limit abusive attempts.',
            ] },
            'We never ask for your real name, ID number, phone number or address.',
          ],
        },
        {
          heading: '2. Why we collect it',
          body: [
            { list: [
              'To provide and maintain the service: signing in, saving your work, syncing reading progress, showing comments and ratings.',
              'To compute reading and writing statistics, levels and rankings.',
              'To review content, handle reports and keep the platform orderly.',
              'For security: preventing account theft, brute-force attempts and abuse.',
              'To measure the platform\'s traffic in aggregate, without identifying anyone, to improve the service and to show partners the size of the platform.',
            ] },
          ],
        },
        {
          heading: '3. What other members can see',
          body: [
            'Other members can see your display name, your author name and bio, your published novels and chapters, and your comments. Your username is never shown to other members; ratings are anonymous, only the average and the count are shown.',
            'Your bookshelves, reading progress and statistics are visible to you only.',
          ],
        },
        {
          heading: '4. How long, where, by whom and how',
          body: [
            { list: [
              'How long: while your account exists, and as long as backups, disputes or the law require. Daily visit records are kept for 400 days; after that only totals that identify no one remain.',
              'Where: on the servers of the site.',
              'By whom: only {operator} and authorized reviewers and managers. We never sell or rent your personal data or give it to third parties, unless the law, a court or an authority requires it, or it is needed to protect the rights of the site and its members.',
              'How: stored and processed electronically.',
            ] },
          ],
        },
        {
          heading: '5. Cookies and browser storage',
          body: [
            'We only use the cookies the service needs to work:',
            { list: [
              'artemis_session: keeps you signed in, renewed every 15 minutes.',
              'artemis_refresh: keeps your sign-in alive for up to 30 days.',
              'artemis_csrf: protects against cross-site request forgery.',
            ] },
            'Your browser also stores preferences such as the language, the reading font size and the reading background; they are never sent to the server.',
            'The site serves its own fonts and uses no third-party trackers or advertising cookies. Should we add advertising or third-party services, we will update this policy first.',
          ],
        },
        {
          heading: '6. Security',
          body: [
            'The whole site uses HTTPS, passwords are hashed, the sign-in state lives in cookies JavaScript cannot read, and sign-in attempts are rate limited. We do our best to protect your data, but no transmission or storage over the internet is completely secure.',
          ],
        },
        {
          heading: '7. Your rights',
          body: [
            'Under Article 3 of the Personal Data Protection Act you may, for your personal data:',
            { list: [
              'ask what we hold or ask to review it;',
              'ask for a copy;',
              'ask us to complete or correct it;',
              'ask us to stop collecting, processing or using it;',
              'ask us to delete it.',
            ] },
            'You can change your display name, password and author details yourself on the Settings and Author profile pages; for anything else, contact us through {contact} and we will act once we have confirmed your identity. Deleting your account deletes or anonymizes your novels and comments and cannot be undone.',
            'You may choose not to provide data, but some features (such as registering and signing in) will then not work.',
          ],
        },
        {
          heading: '8. Minors',
          body: [
            'Users under 18 may only use the service after a parent or guardian has read and agreed to this policy.',
          ],
        },
        {
          heading: '9. Changes to this policy',
          body: [
            'We may change this policy; the new version is published on this page with a new effective date. After a major change you will be asked to agree again the next time you use the service.',
          ],
        },
        {
          heading: '10. Contact',
          body: [
            'For questions about this policy or your personal data, contact us through {contact}.',
          ],
        },
      ],
    },

    copyright: {
      title: 'Copyright Notice',
      summary: '{site} respects and protects the copyright of creators. This notice explains who owns the content on the site and what happens when infringement is reported. This English text is a translation: where it differs from the Traditional Chinese version, the Chinese version prevails.',
      sections: [
        {
          heading: '1. Copyright in the works',
          body: [
            'The copyright in the novels, chapters and comments members post belongs to their authors or the original rights holders. {operator} uses them only as the Terms of Service allow, to show and promote them on the site.',
            'Without the author\'s consent, no one may reproduce, repost, adapt, make available, publish or otherwise use the works on the site, including copying them to other sites, making e-books of them or using them to train AI models.',
          ],
        },
        {
          heading: '2. The site\'s copyright and trademarks',
          body: [
            'The rights in the name, logo, design, artwork and software of {site} belong to {operator} or its licensors. The name and logo are protected as trademarks; do not use them, or names or logos that could be mistaken for the site\'s, without written permission.',
          ],
        },
        {
          heading: '3. What authors confirm',
          body: [
            'By posting, authors confirm that the content is their own or properly licensed and infringes no one\'s rights. Quotations from other works must stay within fair use and name their source.',
            'The same applies to text written with the AI writing assistant: the author checks it infringes no one\'s rights before publishing it.',
          ],
        },
        {
          heading: '4. Reporting infringement',
          body: [
            'If you believe content on the site infringes your copyright, send a notice through {contact} with:',
            { list: [
              'the name and contact details of the rights holder;',
              'the work infringed and the rights you hold (for example where the original was published);',
              'where the content is on the site (novel title, chapter or URL);',
              'a statement that you believe in good faith the content is not authorized by the rights holder and that the notice is accurate;',
              'the signature of the rights holder or their agent.',
            ] },
            'Once we receive a complete notice we check it promptly, unlist or hide the content where needed, and tell the member who posted it.',
          ],
        },
        {
          heading: '5. Counter-notice',
          body: [
            'A member whose content was removed and who believes they hold the rights may send a counter-notice through {contact}, with reasons and evidence. We pass it on to the reporter; if the reporter takes no legal action within a reasonable time, we may restore the content.',
          ],
        },
        {
          heading: '6. Repeat infringers',
          body: [
            'We disable the accounts of members found to have infringed copyright repeatedly.',
          ],
        },
        {
          heading: '7. Contact',
          body: [
            'For copyright questions, contact us through {contact}.',
          ],
        },
      ],
    },
  },
}

export default en
