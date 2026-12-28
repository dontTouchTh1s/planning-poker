(function () {
  "use strict";

  const LANG_KEY = "pp_lang";
  const SUPPORTED = ["en", "fa"];
  const RTL = { fa: true };
  const LABELS = { en: "English", fa: "فارسی" };

  const DICT = {
    en: {
      "app.title": "Planning Poker",
      "a11y.skipToMain": "Skip to main content",

      "theme.toggleDark": "Toggle dark mode",
      "theme.switchToLight": "Switch to light mode",
      "theme.switchToDark": "Switch to dark mode",
      "lang.label": "Language",

      "landing.heroLine1": "Estimate together,",
      "landing.heroLine2": "without the guesswork.",
      "landing.intro":
        "Create a room, share the link, and let your team vote in real time. No sign-up, no install.",
      "landing.foot":
        "Works on localhost and across your local network. The creator becomes the facilitator. Install it as an app from your browser menu for an offline-ready shell.",

      "form.name": "Your name",
      "form.roomName": "Room name",
      "form.topic": "First voting topic",
      "form.deck": "Voting scale",
      "form.passcode": "Room passcode (optional)",
      "form.create": "Create game",
      "form.creating": "Creating...",
      "form.code": "Room link or code",
      "form.join": "Join",

      "deck.fibonacci": "Fibonacci (0, 1, 2, 3, 5, 8, 13, 21…)",
      "deck.modified": "Modified Fibonacci (0, ½, 1, 2, 3…)",
      "deck.powers": "Powers of two (0, 1, 2, 4, 8…)",
      "deck.tshirt": "T-shirt sizes (XS–XXL)",
      "deck.hours": "Hours (any number)",

      "error.enterName": "Enter your name to create a game.",
      "error.createFailed": "Could not create the game.",
      "error.badLink": "That room link does not look right.",

      "room.home": "Planning Poker home",
      "room.locked": "Locked",
      "room.rename": "Rename room",
      "room.voting": "Voting",
      "room.newTopic": "New voting topic",
      "room.joinGame": "Join game",
      "room.invite": "Invite players",
      "room.menu": "Room menu",
      "room.docTitle": "{room} · Planning Poker",

      "conn.connecting": "Connecting…",
      "conn.connected": "Connected",
      "conn.reconnecting": "Reconnecting…",
      "conn.reconnected": "Reconnected.",
      "conn.offline": "You’re offline. Waiting for the network…",
      "conn.lost": "Connection lost — reconnecting…",

      "error.loadRoom": "Could not load the room.",
      "error.requestFailed": "Request failed.",
      "error.refreshRoom": "Could not refresh the room.",

      "table.aria": "Poker table",
      "table.waiting": "Waiting for players’ votes…",
      "table.average": "average",
      "table.weightedAverage": "weighted average",
      "table.results": "Results",
      "table.minMax": "min {min} · max {max}",
      "table.watching": " · {count} watching",
      "table.allVotesIn": "All votes are in",
      "table.waitingVotes": "Waiting for players’ votes…",
      "table.noVoters": "No voters yet — share the invite link.",
      "table.votedOf": "{voted} of {total} voters voted",
      "table.voterOne": "voter",
      "table.voterMany": "voters",

      "controls.reveal": "Reveal votes",
      "controls.newTopic": "New topic",
      "controls.reset": "Reset round",
      "controls.timerLength": "Timer length",
      "controls.startTimer": "Start timer",
      "controls.stopTimer": "Stop timer",
      "timer.min1": "1 min",
      "timer.min2": "2 min",
      "timer.min3": "3 min",
      "timer.min5": "5 min",
      "timer.min10": "10 min",
      "timer.min15": "15 min",
      "timer.timesUp": "Time’s up",
      "timer.remaining": "Time remaining: {time}",

      "queue.title": "Topic queue",
      "queue.next": "Start next topic",
      "queue.empty": "No topics queued.",
      "queue.add": "Add a topic to the queue",
      "queue.addBtn": "Add topic",
      "queue.queued": "{count} queued",
      "queue.moveUp": "Move up",
      "queue.moveDown": "Move down",
      "queue.remove": "Remove from queue",
      "queue.moveUpAria": "Move topic up: {topic}",
      "queue.moveDownAria": "Move topic down: {topic}",
      "queue.removeAria": "Remove topic from queue: {topic}",

      "watcher.title": "You’re watching",
      "watcher.text":
        "You can follow the room and see results, but you can’t cast a vote.",

      "deck.choose": "Choose your card",
      "deck.enterEstimate": "Enter your estimate",
      "deck.hours": "Estimated hours",
      "deck.vote": "Vote",
      "deck.hintJoin": "Join the game to cast your vote.",
      "deck.hintRevealed":
        "Results are revealed. Change a card to start a new vote.",
      "deck.hintHidden":
        "Your vote stays hidden until the facilitator reveals the cards.",

      "history.title": "Round history",
      "history.exportJson": "Export JSON",
      "history.exportCsv": "Export CSV",
      "history.untitled": "Untitled topic",
      "history.avg": "avg {value}",
      "history.spread": "min {min} · max {max} · σ {std}",
      "history.confidence": "{pct}% confidence",
      "history.noVotes": "No votes recorded.",

      "results.noVotes": "No votes were cast.",

      "consensus.strong": "Strong agreement",
      "consensus.good": "Good agreement",
      "consensus.some": "Some disagreement",
      "consensus.split": "Split decision",
      "consensus.consensus": "Consensus",
      "consensus.mixed": "Mixed estimates",
      "consensus.detailStd": "std dev {std} · confidence {pct}%",
      "consensus.same": "everyone picked the same estimate",
      "consensus.distinct": "{count} distinct estimates",

      "seat.anonymous": "Anonymous",
      "seat.watching": "watching",
      "seat.changeWeight": "Change vote weight and role",
      "seat.changeSettingsFor": "Change settings for {name}",
      "seat.watcher": "Watcher",
      "seat.voteWeight": "Vote weight",

      "notfound.docTitle": "Room not found · Planning Poker",
      "notfound.title": "Room not found",
      "notfound.text":
        "This room may have expired or the link is incomplete.",
      "notfound.closedTitle": "Room closed",
      "notfound.closedText": "This room was deleted by the facilitator.",
      "notfound.removedTitle": "You were removed",
      "notfound.removedText": "The facilitator removed you from this room.",
      "notfound.create": "Create a new game",

      "join.title": "Join the game",
      "join.text":
        "Pick a display name so the team knows who voted.",
      "join.name": "Your name",
      "join.how": "How are you joining?",
      "join.voter": "Voter",
      "join.voterText": "Cast an estimate and get a weighted card.",
      "join.watcher": "Watcher",
      "join.watcherText": "Follow the discussion without voting.",
      "join.passcode": "Room passcode",
      "join.lockedNote":
        "This room is locked. Existing participants can rejoin; new players need the facilitator to unlock it.",
      "join.notNow": "Not now",
      "join.submit": "Join game",
      "join.errorName":
        "Enter a name so teammates can see who voted.",

      "topic.title": "New voting topic",
      "topic.text":
        "Starting a topic clears the current round for everyone.",
      "topic.label": "Topic",
      "topic.deck": "Voting scale",
      "topic.cancel": "Cancel",
      "topic.submit": "Start voting",
      "topic.errorEmpty": "Enter a topic to vote on.",

      "rename.title": "Rename room",
      "rename.roomName": "Room name",
      "rename.cancel": "Cancel",
      "rename.save": "Save",
      "rename.errorEmpty": "Enter a room name.",

      "participant.title": "Participant settings",
      "participant.titleFor": "Settings for {name}",
      "participant.text":
        "Only the facilitator can change vote weight and role.",
      "participant.label": "Participant",
      "participant.voter": "Voter",
      "participant.watcher": "Watcher",
      "participant.weight": "Vote weight",
      "participant.weightPresets": "Weight presets",
      "participant.weightHint":
        "Weights apply to the current topic and affect the weighted average.",
      "participant.watcherOnly": "Watcher only",
      "participant.watcherText":
        "Watchers are present but cannot cast a vote.",
      "participant.makeFacilitator": "Make facilitator",
      "participant.remove": "Remove from room",
      "participant.cancel": "Cancel",
      "participant.save": "Save",

      "invite.title": "Invite players",
      "invite.text":
        "Anyone on this network with the link can join this room.",
      "invite.shareUsing": "Share using",
      "invite.roomLink": "Room link",
      "invite.message": "Invite message",
      "invite.qrAlt": "QR code for the room link",
      "invite.scan": "Scan to join",
      "invite.qrUnavailable": "QR code unavailable.",
      "invite.close": "Close",
      "invite.copyMessage": "Copy message",
      "invite.copyLink": "Copy link",
      "invite.messageTemplate":
        'Join our planning poker room "{room}": {link}',
      "invite.current": "{base} (current)",

      "menu.title": "Room menu",
      "menu.lock": "Lock joins",
      "menu.unlock": "Unlock joins",
      "menu.passcode": "Set or change passcode",
      "menu.extend": "Extend room (12 hours)",
      "menu.recovery": "Show recovery code",
      "menu.delete": "Delete room",
      "menu.reclaim": "Reclaim facilitator",
      "menu.shortcuts": "Keyboard shortcuts",
      "menu.leave": "Leave room",
      "menu.close": "Close",
      "menu.statusLocked": "Joins are locked.",
      "menu.statusOpen": "Joins are open.",
      "menu.passcodeRequired": "Passcode required to join.",
      "menu.noPasscode": "No passcode set.",
      "menu.topicQueued": "{count} topic queued.",
      "menu.topicsQueued": "{count} topics queued.",
      "menu.reclaimWatcherHint": "Join as a voter to reclaim facilitator",

      "passcode.title": "Room passcode",
      "passcode.text":
        "New players must enter this passcode to join. Leave it empty to remove the passcode.",
      "passcode.label": "Passcode (4–32 characters)",
      "passcode.cancel": "Cancel",
      "passcode.save": "Save passcode",

      "recovery.title": "Facilitator recovery code",
      "recovery.text":
        "Save this code somewhere safe. Any voter in this room can enter it to reclaim facilitator access if the host loses their session.",
      "recovery.label": "Recovery code",
      "recovery.copy": "Copy code",
      "recovery.saved": "I saved it",
      "recovery.none": "No saved recovery code was found in this browser.",

      "reclaim.title": "Reclaim facilitator",
      "reclaim.text":
        "Enter the room recovery code to become the facilitator again. You need to be a voter in this room.",
      "reclaim.label": "Recovery code",
      "reclaim.cancel": "Cancel",
      "reclaim.submit": "Reclaim facilitator",
      "reclaim.errorEmpty": "Enter the recovery code.",

      "shortcuts.title": "Keyboard shortcuts",
      "shortcuts.reveal": "Reveal votes (facilitator)",
      "shortcuts.newTopic": "New voting topic (facilitator)",
      "shortcuts.timer": "Start the voting timer (facilitator)",
      "shortcuts.queue": "Add a topic to the queue (facilitator)",
      "shortcuts.invite": "Open invite dialog",
      "shortcuts.help": "Show this help",
      "shortcuts.closeDialog": "Close dialog",
      "shortcuts.close": "Close",

      "role.watcherHint":
        "You’re watching this room. The facilitator controls voting and weights.",
      "role.voterHint":
        "The facilitator reveals the cards, starts topics, and can adjust vote weights.",

      "announce.revealedAvg": "Results revealed. Average {avg}.",
      "announce.revealed": "Results revealed.",
      "announce.newTopic": "New topic: {topic}",
      "announce.roomLocked": "Room locked.",
      "announce.roomUnlocked": "Room unlocked.",
      "announce.timerFinished": "Voting timer finished.",
      "announce.removed": "You were removed from the room.",
      "announce.roomClosed": "Room closed.",

      "confirm.nextTopic":
        "Start the next topic? The current unrevealed votes will be discarded.",
      "confirm.deleteRoom":
        "Delete this room for everyone? This cannot be undone.",
      "confirm.leaveMod":
        "Leave this room? Facilitator access will be handed to the next voter.",
      "confirm.leave": "Leave this room?",
      "confirm.makeFacilitator": "Make {name} the facilitator?",
      "confirm.remove": "Remove {name} from the room?",

      "toast.roundReset": "Round reset.",
      "toast.topicStarted": "New voting topic started.",
      "toast.roomRenamed": "Room name updated.",
      "toast.inviteLinkCopied": "Invite link copied.",
      "toast.inviteMsgCopied": "Invite message copied.",
      "toast.copyFailedLink":
        "Copy failed — the link is selected, press ⌘C or Ctrl+C.",
      "toast.copyFailedMsg":
        "Copy failed — the message is selected, press ⌘C or Ctrl+C.",
      "toast.copyFailedCode":
        "Copy failed — select the code and copy it manually.",
      "toast.roomLocked": "Room locked.",
      "toast.roomUnlocked": "Room unlocked.",
      "toast.passcodeSaved": "Room passcode saved.",
      "toast.passcodeRemoved": "Room passcode removed.",
      "toast.extended": "Room kept active for 12 more hours.",
      "toast.recoveryCopied": "Recovery code copied.",
      "toast.timerStarted": "Voting timer started.",
      "toast.timerStopped": "Voting timer stopped.",
      "toast.reclaimed": "You’re the facilitator again.",
      "toast.facilitatorTransferred": "Facilitator transferred.",
      "toast.participantRemoved": "Participant removed.",
      "toast.participantSaved": "Participant settings saved.",
      "toast.timesUp": "Time’s up!",
      "toast.enterHours": "Enter a number of hours first.",
    },

    fa: {
      "app.title": "پوکر برنامه‌ریزی",
      "a11y.skipToMain": "رفتن به محتوای اصلی",

      "theme.toggleDark": "تغییر حالت تاریک",
      "theme.switchToLight": "تغییر به حالت روشن",
      "theme.switchToDark": "تغییر به حالت تاریک",
      "lang.label": "زبان",

      "landing.heroLine1": "با هم تخمین بزنید،",
      "landing.heroLine2": "بدون حدس و گمان.",
      "landing.intro":
        "یک اتاق بسازید، لینک را به اشتراک بگذارید و بگذارید تیم‌تان در لحظه رأی بدهد. بدون ثبت‌نام، بدون نصب.",
      "landing.foot":
        "روی لوکال‌هاست و شبکه محلی شما کار می‌کند. سازنده اتاق نقش تسهیل‌گر را می‌گیرد. برای پوسته آفلاین، آن را از منوی مرورگر به‌صورت برنامه نصب کنید.",

      "form.name": "نام شما",
      "form.roomName": "نام اتاق",
      "form.topic": "اولین موضوع رأی‌گیری",
      "form.deck": "مقیاس رأی‌گیری",
      "form.passcode": "رمز اتاق (اختیاری)",
      "form.create": "ساخت بازی",
      "form.creating": "در حال ساخت...",
      "form.code": "لینک یا کد اتاق",
      "form.join": "ورود",

      "deck.fibonacci": "فیبوناچی (۰، ۱، ۲، ۳، ۵، ۸، ۱۳، ۲۱…)",
      "deck.modified": "فیبوناچی اصلاح‌شده (۰، ½، ۱، ۲، ۳…)",
      "deck.powers": "توان‌های دو (۰، ۱، ۲، ۴، ۸…)",
      "deck.tshirt": "سایزهای تی‌شرت (XS–XXL)",
      "deck.hours": "ساعت (هر عددی)",

      "error.enterName": "برای ساخت بازی نام خود را وارد کنید.",
      "error.createFailed": "ساخت بازی ممکن نشد.",
      "error.badLink": "این لینک اتاق درست به نظر نمی‌رسد.",

      "room.home": "خانه پوکر برنامه‌ریزی",
      "room.locked": "قفل‌شده",
      "room.rename": "تغییر نام اتاق",
      "room.voting": "رأی‌گیری",
      "room.newTopic": "موضوع رأی‌گیری جدید",
      "room.joinGame": "ورود به بازی",
      "room.invite": "دعوت بازیکنان",
      "room.menu": "منوی اتاق",
      "room.docTitle": "{room} · پوکر برنامه‌ریزی",

      "conn.connecting": "در حال اتصال…",
      "conn.connected": "متصل",
      "conn.reconnecting": "در حال اتصال دوباره…",
      "conn.reconnected": "دوباره متصل شد.",
      "conn.offline": "آفلاین هستید. در انتظار شبکه…",
      "conn.lost": "اتصال قطع شد — در حال اتصال دوباره…",

      "error.loadRoom": "بارگذاری اتاق ممکن نشد.",
      "error.requestFailed": "درخواست ناموفق بود.",
      "error.refreshRoom": "به‌روزرسانی اتاق ممکن نشد.",

      "table.aria": "میز پوکر",
      "table.waiting": "در انتظار رأی بازیکنان…",
      "table.average": "میانگین",
      "table.weightedAverage": "میانگین وزنی",
      "table.results": "نتایج",
      "table.minMax": "کمینه {min} · بیشینه {max}",
      "table.watching": " · {count} تماشاگر",
      "table.allVotesIn": "همه رأی‌ها ثبت شد",
      "table.waitingVotes": "در انتظار رأی بازیکنان…",
      "table.noVoters": "هنوز رأی‌دهنده‌ای نیست — لینک دعوت را به اشتراک بگذارید.",
      "table.votedOf": "{voted} از {total} رأی‌دهنده رأی داده‌اند",
      "table.voterOne": "رأی‌دهنده",
      "table.voterMany": "رأی‌دهنده",

      "controls.reveal": "نمایش رأی‌ها",
      "controls.newTopic": "موضوع جدید",
      "controls.reset": "بازنشانی دور",
      "controls.timerLength": "مدت زمان‌سنج",
      "controls.startTimer": "شروع زمان‌سنج",
      "controls.stopTimer": "توقف زمان‌سنج",
      "timer.min1": "۱ دقیقه",
      "timer.min2": "۲ دقیقه",
      "timer.min3": "۳ دقیقه",
      "timer.min5": "۵ دقیقه",
      "timer.min10": "۱۰ دقیقه",
      "timer.min15": "۱۵ دقیقه",
      "timer.timesUp": "زمان تمام شد",
      "timer.remaining": "زمان باقی‌مانده: {time}",

      "queue.title": "صف موضوعات",
      "queue.next": "شروع موضوع بعدی",
      "queue.empty": "هیچ موضوعی در صف نیست.",
      "queue.add": "افزودن موضوع به صف",
      "queue.addBtn": "افزودن موضوع",
      "queue.queued": "{count} در صف",
      "queue.moveUp": "انتقال به بالا",
      "queue.moveDown": "انتقال به پایین",
      "queue.remove": "حذف از صف",
      "queue.moveUpAria": "انتقال موضوع به بالا: {topic}",
      "queue.moveDownAria": "انتقال موضوع به پایین: {topic}",
      "queue.removeAria": "حذف موضوع از صف: {topic}",

      "watcher.title": "شما در حال تماشا هستید",
      "watcher.text":
        "می‌توانید اتاق را دنبال کنید و نتایج را ببینید، اما نمی‌توانید رأی بدهید.",

      "deck.choose": "کارت خود را انتخاب کنید",
      "deck.enterEstimate": "تخمین خود را وارد کنید",
      "deck.hours": "ساعت تخمینی",
      "deck.vote": "رأی",
      "deck.hintJoin": "برای رأی دادن به بازی بپیوندید.",
      "deck.hintRevealed":
        "نتایج نمایش داده شد. برای شروع رأی‌گیری جدید کارت را تغییر دهید.",
      "deck.hintHidden":
        "رأی شما تا زمانی که تسهیل‌گر کارت‌ها را نمایش دهد پنهان می‌ماند.",

      "history.title": "تاریخچه دورها",
      "history.exportJson": "خروجی JSON",
      "history.exportCsv": "خروجی CSV",
      "history.untitled": "موضوع بدون عنوان",
      "history.avg": "میانگین {value}",
      "history.spread": "کمینه {min} · بیشینه {max} · σ {std}",
      "history.confidence": "{pct}٪ اطمینان",
      "history.noVotes": "هیچ رأی‌ای ثبت نشد.",

      "results.noVotes": "هیچ رأی‌ای داده نشد.",

      "consensus.strong": "توافق قوی",
      "consensus.good": "توافق خوب",
      "consensus.some": "اختلاف جزئی",
      "consensus.split": "تصمیم دوقطبی",
      "consensus.consensus": "اجماع",
      "consensus.mixed": "تخمین‌های متفاوت",
      "consensus.detailStd": "انحراف معیار {std} · اطمینان {pct}٪",
      "consensus.same": "همه یک تخمین را انتخاب کردند",
      "consensus.distinct": "{count} تخمین متمایز",

      "seat.anonymous": "ناشناس",
      "seat.watching": "تماشاگر",
      "seat.changeWeight": "تغییر وزن رأی و نقش",
      "seat.changeSettingsFor": "تغییر تنظیمات {name}",
      "seat.watcher": "تماشاگر",
      "seat.voteWeight": "وزن رأی",

      "notfound.docTitle": "اتاق پیدا نشد · پوکر برنامه‌ریزی",
      "notfound.title": "اتاق پیدا نشد",
      "notfound.text":
        "ممکن است این اتاق منقضی شده باشد یا لینک ناقص باشد.",
      "notfound.closedTitle": "اتاق بسته شد",
      "notfound.closedText": "این اتاق توسط تسهیل‌گر حذف شد.",
      "notfound.removedTitle": "شما حذف شدید",
      "notfound.removedText": "تسهیل‌گر شما را از این اتاق حذف کرد.",
      "notfound.create": "ساخت بازی جدید",

      "join.title": "ورود به بازی",
      "join.text":
        "یک نام نمایشی انتخاب کنید تا تیم بداند چه کسی رأی داده است.",
      "join.name": "نام شما",
      "join.how": "چگونه وارد می‌شوید؟",
      "join.voter": "رأی‌دهنده",
      "join.voterText": "تخمین بدهید و کارت وزن‌دار دریافت کنید.",
      "join.watcher": "تماشاگر",
      "join.watcherText": "بدون رأی دادن گفتگو را دنبال کنید.",
      "join.passcode": "رمز اتاق",
      "join.lockedNote":
        "این اتاق قفل است. شرکت‌کنندگان قبلی می‌توانند دوباره وارد شوند؛ بازیکنان جدید برای ورود نیاز دارند تسهیل‌گر قفل را باز کند.",
      "join.notNow": "الان نه",
      "join.submit": "ورود به بازی",
      "join.errorName":
        "نامی وارد کنید تا هم‌تیمی‌ها ببینند چه کسی رأی داده است.",

      "topic.title": "موضوع رأی‌گیری جدید",
      "topic.text":
        "شروع یک موضوع، دور فعلی را برای همه پاک می‌کند.",
      "topic.label": "موضوع",
      "topic.deck": "مقیاس رأی‌گیری",
      "topic.cancel": "لغو",
      "topic.submit": "شروع رأی‌گیری",
      "topic.errorEmpty": "موضوعی برای رأی‌گیری وارد کنید.",

      "rename.title": "تغییر نام اتاق",
      "rename.roomName": "نام اتاق",
      "rename.cancel": "لغو",
      "rename.save": "ذخیره",
      "rename.errorEmpty": "نام اتاق را وارد کنید.",

      "participant.title": "تنظیمات شرکت‌کننده",
      "participant.titleFor": "تنظیمات {name}",
      "participant.text":
        "فقط تسهیل‌گر می‌تواند وزن رأی و نقش را تغییر دهد.",
      "participant.label": "شرکت‌کننده",
      "participant.voter": "رأی‌دهنده",
      "participant.watcher": "تماشاگر",
      "participant.weight": "وزن رأی",
      "participant.weightPresets": "پیش‌تنظیم‌های وزن",
      "participant.weightHint":
        "وزن‌ها روی موضوع فعلی اعمال می‌شوند و میانگین وزنی را تحت تأثیر قرار می‌دهند.",
      "participant.watcherOnly": "فقط تماشاگر",
      "participant.watcherText":
        "تماشاگران حاضرند اما نمی‌توانند رأی بدهند.",
      "participant.makeFacilitator": "تعیین به‌عنوان تسهیل‌گر",
      "participant.remove": "حذف از اتاق",
      "participant.cancel": "لغو",
      "participant.save": "ذخیره",

      "invite.title": "دعوت بازیکنان",
      "invite.text":
        "هر کسی در این شبکه که لینک را داشته باشد می‌تواند به این اتاق بپیوندد.",
      "invite.shareUsing": "اشتراک‌گذاری با",
      "invite.roomLink": "لینک اتاق",
      "invite.message": "پیام دعوت",
      "invite.qrAlt": "کد QR برای لینک اتاق",
      "invite.scan": "برای ورود اسکن کنید",
      "invite.qrUnavailable": "کد QR در دسترس نیست.",
      "invite.close": "بستن",
      "invite.copyMessage": "کپی پیام",
      "invite.copyLink": "کپی لینک",
      "invite.messageTemplate":
        'به اتاق پوکر برنامه‌ریزی ما بپیوندید: «{room}» {link}',
      "invite.current": "{base} (فعلی)",

      "menu.title": "منوی اتاق",
      "menu.lock": "قفل ورود",
      "menu.unlock": "باز کردن ورود",
      "menu.passcode": "تنظیم یا تغییر رمز",
      "menu.extend": "تمدید اتاق (۱۲ ساعت)",
      "menu.recovery": "نمایش کد بازیابی",
      "menu.delete": "حذف اتاق",
      "menu.reclaim": "بازپس‌گیری نقش تسهیل‌گر",
      "menu.shortcuts": "میانبرهای صفحه‌کلید",
      "menu.leave": "خروج از اتاق",
      "menu.close": "بستن",
      "menu.statusLocked": "ورود قفل است.",
      "menu.statusOpen": "ورود باز است.",
      "menu.passcodeRequired": "برای ورود رمز لازم است.",
      "menu.noPasscode": "رمزی تنظیم نشده است.",
      "menu.topicQueued": "{count} موضوع در صف است.",
      "menu.topicsQueued": "{count} موضوع در صف است.",
      "menu.reclaimWatcherHint":
        "برای بازپس‌گیری تسهیل‌گر به‌عنوان رأی‌دهنده وارد شوید",

      "passcode.title": "رمز اتاق",
      "passcode.text":
        "بازیکنان جدید برای پیوستن باید این رمز را وارد کنند. برای حذف رمز آن را خالی بگذارید.",
      "passcode.label": "رمز (۴ تا ۳۲ کاراکتر)",
      "passcode.cancel": "لغو",
      "passcode.save": "ذخیره رمز",

      "recovery.title": "کد بازیابی تسهیل‌گر",
      "recovery.text":
        "این کد را در جای امنی ذخیره کنید. هر رأی‌دهنده‌ای در این اتاق می‌تواند با وارد کردن آن، در صورت از دست رفتن نشست میزبان، دسترسی تسهیل‌گر را بازپس گیرد.",
      "recovery.label": "کد بازیابی",
      "recovery.copy": "کپی کد",
      "recovery.saved": "ذخیره کردم",
      "recovery.none":
        "هیچ کد بازیابی ذخیره‌شده‌ای در این مرورگر پیدا نشد.",

      "reclaim.title": "بازپس‌گیری نقش تسهیل‌گر",
      "reclaim.text":
        "برای اینکه دوباره تسهیل‌گر شوید، کد بازیابی اتاق را وارد کنید. باید در این اتاق رأی‌دهنده باشید.",
      "reclaim.label": "کد بازیابی",
      "reclaim.cancel": "لغو",
      "reclaim.submit": "بازپس‌گیری تسهیل‌گر",
      "reclaim.errorEmpty": "کد بازیابی را وارد کنید.",

      "shortcuts.title": "میانبرهای صفحه‌کلید",
      "shortcuts.reveal": "نمایش رأی‌ها (تسهیل‌گر)",
      "shortcuts.newTopic": "موضوع رأی‌گیری جدید (تسهیل‌گر)",
      "shortcuts.timer": "شروع زمان‌سنج رأی‌گیری (تسهیل‌گر)",
      "shortcuts.queue": "افزودن موضوع به صف (تسهیل‌گر)",
      "shortcuts.invite": "باز کردن پنجره دعوت",
      "shortcuts.help": "نمایش این راهنما",
      "shortcuts.closeDialog": "بستن پنجره",
      "shortcuts.close": "بستن",

      "role.watcherHint":
        "شما در حال تماشای این اتاق هستید. تسهیل‌گر رأی‌گیری و وزن‌ها را کنترل می‌کند.",
      "role.voterHint":
        "تسهیل‌گر کارت‌ها را نمایش می‌دهد، موضوع‌ها را شروع می‌کند و می‌تواند وزن رأی‌ها را تنظیم کند.",

      "announce.revealedAvg": "نتایج نمایش داده شد. میانگین {avg}.",
      "announce.revealed": "نتایج نمایش داده شد.",
      "announce.newTopic": "موضوع جدید: {topic}",
      "announce.roomLocked": "اتاق قفل شد.",
      "announce.roomUnlocked": "قفل اتاق باز شد.",
      "announce.timerFinished": "زمان‌سنج رأی‌گیری به پایان رسید.",
      "announce.removed": "شما از اتاق حذف شدید.",
      "announce.roomClosed": "اتاق بسته شد.",

      "confirm.nextTopic":
        "موضوع بعدی شروع شود؟ رأی‌های نمایش‌داده‌نشده فعلی حذف می‌شوند.",
      "confirm.deleteRoom":
        "این اتاق برای همه حذف شود؟ این کار قابل بازگشت نیست.",
      "confirm.leaveMod":
        "از این اتاق خارج شوید؟ دسترسی تسهیل‌گر به رأی‌دهنده بعدی منتقل می‌شود.",
      "confirm.leave": "از این اتاق خارج شوید؟",
      "confirm.makeFacilitator": "{name} تسهیل‌گر شود؟",
      "confirm.remove": "{name} از اتاق حذف شود؟",

      "toast.roundReset": "دور بازنشانی شد.",
      "toast.topicStarted": "موضوع رأی‌گیری جدید شروع شد.",
      "toast.roomRenamed": "نام اتاق به‌روزرسانی شد.",
      "toast.inviteLinkCopied": "لینک دعوت کپی شد.",
      "toast.inviteMsgCopied": "پیام دعوت کپی شد.",
      "toast.copyFailedLink":
        "کپی ناموفق بود — لینک انتخاب شده است، ⌘C یا Ctrl+C را فشار دهید.",
      "toast.copyFailedMsg":
        "کپی ناموفق بود — پیام انتخاب شده است، ⌘C یا Ctrl+C را فشار دهید.",
      "toast.copyFailedCode":
        "کپی ناموفق بود — کد را انتخاب و دستی کپی کنید.",
      "toast.roomLocked": "اتاق قفل شد.",
      "toast.roomUnlocked": "قفل اتاق باز شد.",
      "toast.passcodeSaved": "رمز اتاق ذخیره شد.",
      "toast.passcodeRemoved": "رمز اتاق حذف شد.",
      "toast.extended": "اتاق ۱۲ ساعت دیگر فعال ماند.",
      "toast.recoveryCopied": "کد بازیابی کپی شد.",
      "toast.timerStarted": "زمان‌سنج رأی‌گیری شروع شد.",
      "toast.timerStopped": "زمان‌سنج رأی‌گیری متوقف شد.",
      "toast.reclaimed": "شما دوباره تسهیل‌گر هستید.",
      "toast.facilitatorTransferred": "نقش تسهیل‌گر منتقل شد.",
      "toast.participantRemoved": "شرکت‌کننده حذف شد.",
      "toast.participantSaved": "تنظیمات شرکت‌کننده ذخیره شد.",
      "toast.timesUp": "زمان تمام شد!",
      "toast.enterHours": "ابتدا تعداد ساعت را وارد کنید.",
    },
  };

  function normalize(value) {
    const base = String(value || "").toLowerCase().split("-")[0];
    return SUPPORTED.indexOf(base) === -1 ? null : base;
  }

  function storedLang() {
    try {
      return normalize(localStorage.getItem(LANG_KEY));
    } catch (_) {
      return null;
    }
  }

  function browserLang() {
    const list = navigator.languages || [navigator.language || "en"];
    for (let i = 0; i < list.length; i += 1) {
      const lang = normalize(list[i]);
      if (lang) return lang;
    }
    return "en";
  }

  let current = storedLang() || browserLang();

  function interpolate(str, vars) {
    if (!vars) return str;
    return str.replace(/\{(\w+)\}/g, function (match, key) {
      return Object.prototype.hasOwnProperty.call(vars, key)
        ? String(vars[key])
        : match;
    });
  }

  function t(key, vars) {
    const table = DICT[current] || DICT.en;
    let value = table[key];
    if (value === undefined) value = DICT.en[key];
    if (value === undefined) return key;
    return interpolate(value, vars);
  }

  function locale() {
    return current === "fa" ? "fa-IR" : "en-US";
  }

  function apply(root) {
    const scope = root || document;
    document.documentElement.lang = current;
    document.documentElement.dir = RTL[current] ? "rtl" : "ltr";
    const titleKey = document.documentElement.getAttribute("data-i18n-title");
    if (titleKey) document.title = t(titleKey);

    scope.querySelectorAll("[data-i18n]").forEach(function (el) {
      el.textContent = t(el.getAttribute("data-i18n"));
    });

    scope.querySelectorAll("[data-i18n-attr]").forEach(function (el) {
      el.getAttribute("data-i18n-attr")
        .split(";")
        .forEach(function (pair) {
          const index = pair.indexOf(":");
          if (index === -1) return;
          const attr = pair.slice(0, index).trim();
          const key = pair.slice(index + 1).trim();
          if (attr && key) el.setAttribute(attr, t(key));
        });
    });

    document.querySelectorAll("#lang-toggle").forEach(function (select) {
      select.value = current;
    });
  }

  function setLang(lang) {
    const next = normalize(lang);
    if (!next || next === current) return;
    current = next;
    try {
      localStorage.setItem(LANG_KEY, current);
    } catch (_) {
      /* storage may be unavailable */
    }
    apply();
    document.dispatchEvent(
      new CustomEvent("pp:langchange", { detail: { lang: current } })
    );
  }

  function initSwitcher() {
    document.querySelectorAll("#lang-toggle").forEach(function (select) {
      select.replaceChildren();
      SUPPORTED.forEach(function (code) {
        const option = document.createElement("option");
        option.value = code;
        option.textContent = LABELS[code];
        select.appendChild(option);
      });
      select.value = current;
      select.addEventListener("change", function () {
        setLang(select.value);
      });
    });
  }

  window.PP = window.PP || {};
  window.PP.i18n = {
    t: t,
    apply: apply,
    setLang: setLang,
    lang: function () {
      return current;
    },
    locale: locale,
    supported: SUPPORTED.slice(),
  };

  apply();
  initSwitcher();
})();
