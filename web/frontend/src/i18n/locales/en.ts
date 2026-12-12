// English dictionary: the source of truth for every translation key.
// Other locales must have exactly the same shape (checked by `Dictionary`).
// Use {name} placeholders for values passed to t().
const en = {
  brand: {
    name: 'Artemis',
  },
  common: {
    cancel: 'Cancel',
    submit: 'Submit',
    logout: 'Logout',
    language: 'Language',
  },
  errors: {
    generic: 'Something went wrong, please try again.',
    invalidRequest: 'The request was invalid.',
    network: 'Cannot reach the server.',
  },
  login: {
    title: 'Welcome back',
    subtitle: 'Sign in and pick up the story where you left it.',
    username: 'Username',
    password: 'Password',
    submit: 'Sign In',
    submitting: 'Signing in...',
    success: 'Signed in',
    invalidCredentials: 'Invalid username or incorrect password.',
    footnote: 'A quiet place to write your novels.',
  },
  sidebar: {
    tagline: 'Writing Studio',
    nav: {
      home: 'Home',
    },
  },
  home: {
    kicker: 'Home',
    title: 'Tonight, write the next page.',
    subtitle: 'Your stories, chapters and drafts in one place.',
    novelsTitle: 'My Novels',
    novelsBody: 'Your novels will be listed here.',
    chaptersTitle: 'Recent Chapters',
    chaptersBody: 'Pick up where you left off.',
  },
  pager: {
    range: '{from}–{to} of {total}',
    prev: '‹ Prev',
    next: 'Next ›',
    first: 'First page',
    last: 'Last page',
    page: 'Page {page} / {pages}',
  },
  notification: {
    closeError: 'Close error message',
    closeSuccess: 'Close success message',
  },
}

export default en
