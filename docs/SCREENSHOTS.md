# Screenshots

These images are used in the README gallery. They were captured from the
embedded frontend running on the local server with headless Google Chrome.

## Files

| File | View | Theme |
| --- | --- | --- |
| `landing-light.png` | Landing page (create/join forms) | Light |
| `landing-dark.png` | Landing page (create/join forms) | Dark |
| `room.png` | Revealed room with 3 voters, results, insights, history panel | Light |
| `room-dark.png` | Revealed room with 3 voters, results, insights, history panel | Dark |

The room captures show the **Death Star Team** room with topic
"Add CTA to checkout", Fibonacci deck, and votes 5 / 3 / 5 from Sara, Ali, and
Mia. The revealed results show average `4.33`, standard deviation `0.94`, and
confidence `0.78`.

## How they were captured

1. Build and start the app on a free port (port 8080 may be occupied by a local
   proxy):

   ```bash
   make build
   PORT=8090 ./planning-poker
   ```

2. Landing pages, using a dedicated Chrome profile so no stale singleton lock
   is reused:

   ```bash
   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
     --headless=new --hide-scrollbars --disable-gpu \
     --user-data-dir=/tmp/pp-shot-landing \
     --window-size=1440,900 --timeout=3500 \
     --screenshot=docs/screenshots/landing-light.png \
     http://127.0.0.1:8090/

   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
     --headless=new --hide-scrollbars --disable-gpu --force-dark-mode \
     --user-data-dir=/tmp/pp-shot-landing-dark \
     --window-size=1440,900 --timeout=3500 \
     --screenshot=docs/screenshots/landing-dark.png \
     http://127.0.0.1:8090/
   ```

   Dark mode is picked up from the system `prefers-color-scheme` when no
   explicit `pp_theme` preference is stored.

3. Room pages. The creator needs a session cookie, so a small local reverse
   proxy was used to inject the `pp_session` cookie obtained from the room
   creation response, while forwarding everything else to the server on
   `127.0.0.1:8090`. The room was created through the API with the facilitator
   and two voters, votes were cast (`5`, `3`, `5`), and the round was revealed:

   ```bash
   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
     --headless=new --hide-scrollbars --disable-gpu \
     --user-data-dir=/tmp/pp-shot-room \
     --window-size=1440,1280 --timeout=7000 \
     --screenshot=docs/screenshots/room.png \
     http://127.0.0.1:8091/<room-id>

   "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" \
     --headless=new --hide-scrollbars --disable-gpu --force-dark-mode \
     --user-data-dir=/tmp/pp-shot-room-dark \
     --window-size=1440,1280 --timeout=7000 \
     --screenshot=docs/screenshots/room-dark.png \
     http://127.0.0.1:8091/<room-id>
   ```

   `--timeout=<ms>` is required instead of `--virtual-time-budget` because the
   room page keeps an SSE connection open. Give each capture a fresh
   `--user-data-dir` and remove any stale output file first.

   The connection indicator dot is amber in these captures because the local
   proxy stubs the `/events` SSE stream instead of forwarding it to the server.
   The rest of the room state was loaded normally.

## Refreshing

Refresh the screenshots before a release if the layout, Beer CSS theme, or
landing/room markup changed. Keep the same names so the README links stay valid.
