# Invoice App

Create, edit, and track invoices. This is a practice project to try out [Laravel for Go](https://laravel.com/go/docs), built from the [Invoice app](https://www.frontendmentor.io/challenges/invoice-app-i7KaLTQjl) challenge by Frontend Mentor.

Try the demo at [invoice.htrs.io](https://invoice.htrs.io). Please don’t enter real data there.

- List invoices and filter them by status
- Create, edit, and delete invoices, with drafts that may stay incomplete
- Mark pending invoices as paid
- Every visitor gets their own seven sample invoices, sees only their own, and can restore the samples at any time
- Layouts for phone, tablet, and desktop
- Light and dark mode, following your system until you pick one

## Built with

- [Laravel for Go](https://laravel.com/go/docs) 0.7 on Go 1.27, with SQLite
- [Inertia](https://inertiajs.com), [Vue 3](https://vuejs.org), and TypeScript
- [Tailwind CSS](https://tailwindcss.com) 4

## Run it

You need Go 1.27 or later, a current Node.js LTS release, and the [Laravel CLI](https://laravel.com/go/docs/installation#installing-the-laravel-cli). Without the CLI, write `go run .` instead of `laravel`.

```sh
git clone https://github.com/HTRSio/invoice-app-2026.git
cd invoice-app-2026
npm install
cp .env.example .env
laravel key:generate
laravel migrate
npm run dev
```

Then open http://localhost:8000. Your first visit adds the seven sample invoices from the challenge.

## Visitors and their data

Nobody signs in. The session remembers the visitor, and ends after a day without a visit (`SESSION_LIFETIME`). Every night at 03:00 UTC, the `prune-visitors` task deletes the visitors whose session has ended, together with their invoices, `prune-sessions` deletes the sessions themselves, and `cache:prune` deletes the expired rate limits. Sessions don’t contain the visitor’s IP address or browser.

One address can start 30 visitors an hour, and make 120 requests a minute. The app asks search engines not to list it.

[DEPLOYMENT.md](DEPLOYMENT.md) describes how to run the app on a server.

## Where things are

| Folder | What it holds |
| --- | --- |
| `handlers/` | What each page and form does |
| `actions/` | Saving an invoice together with its items, and the sample invoices |
| `visitors/` | Telling visitors apart |
| `commands/` | The nightly cleanup |
| `models/` | Invoices, their items, and how totals and due dates are worked out |
| `database/` | Tables, and factories for tests |
| `resources/js/` | Pages, components, and the layout in Vue |
| `resources/css/app.css` | Colors, type sizes, and the light and dark theme |
| `tests/feature/` | Tests |

## Credits

The design, sample data, icons, and illustration come from [Frontend Mentor](https://www.frontendmentor.io). The design files aren't part of this repository, because they may not be shared. The code started from the Laravel for Go starter application, which is open source under the [MIT license](LICENSE.md).
