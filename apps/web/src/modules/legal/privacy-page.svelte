<script lang="ts">
  import { base } from "#lib/base.ts";
  import LegalArticle from "./components/legal-article.svelte";

  const processors = [
    ["Supabase", "your account email, your sign-in and the database that holds everything you save."],
    ["Google", "your sign-in, only if you choose Google."],
    [
      "Vercel AI Gateway, and the model providers behind it (Anthropic, Voyage AI, OpenAI)",
      "the text, transcript, on-screen text and a few frames of what you save, so it can be summarised, tagged, searched and, for audio, transcribed. Your Ask questions go to the same place.",
    ],
    [
      "Dodo Payments",
      "your email and a name taken from it, and your payment details, if you buy the paid plan. Dodo is the seller and handles tax. Your card never touches our servers.",
    ],
    ["Firebase Cloud Messaging (Google)", "a push token for your phone and the text of each notification we send."],
    ["Telegram", "your messages to the bot and our replies, digests and reminders, only if you link it."],
    [
      "PostHog (EU)",
      "product analytics and error reports. See “Usage data” below.",
    ],
    ["Cloudflare", "serves this site and the web app, and holds the encrypted nightly backups of our database (R2)."],
    ["Our server host", "the virtual server where the Snipple API and its background jobs run. It handles your data while we process it."],
  ] as const;
</script>

<LegalArticle title="Privacy policy">
  <p>
    Snipple is made by Caygnus Tech Pvt. Ltd. This page says what we keep, who
    helps us run it, how long we keep it and how you take it back. We never ask
    for your Instagram, TikTok or any other social password, and we don't sell
    your data or use it for ads.
  </p>

  <h2 class="text-heading">What we keep</h2>
  <ul class="flex list-disc flex-col gap-1 pl-6">
    <li>
      What you save: the link, caption, page text, transcript, on-screen text,
      our summary and tags, your notes, and your folders.
    </li>
    <li>Your account email.</li>
    <li>Your Telegram chat id, if you link Telegram, and a push token for each phone you sign in on.</li>
    <li>How much you've used this month, so we can apply the plan limits.</li>
  </ul>
  <p>
    We don't keep videos, audio or images. Audio and frames sit on our server
    only while a save is processed and are deleted when it finishes. A cleanup
    job removes anything a failed job left behind within 24 hours.
  </p>
  <p>
    From the Snipple extension we receive only the page you ask it to save: its
    link, title, text, description, author and date, links to its media, your
    note, and when the page allows it, its audio and one video frame. It reads
    nothing on pages you don't save, and it collects no browsing history, tab
    list or cookies.
  </p>
  <p>
    People at Snipple don't read your saves, except to fix a problem you
    reported.
  </p>

  <h2 class="text-heading">Who handles it</h2>
  <p>These companies process your data for us, and only for what is listed.</p>
  <ul class="flex list-disc flex-col gap-2 pl-6">
    {#each processors as [name, what] (name)}
      <li><strong>{name}</strong>: {what}</li>
    {/each}
  </ul>
  <h2 class="text-heading">Usage data</h2>
  <p>
    We use PostHog, in its EU region, for product analytics and error reports.
    It sees a random user id, page views, taps and errors, never what you saved,
    what you search for or your email. It sets no cookies. Turn it off in
    Settings, under “Share usage data”. Error reports from our server stay on
    after that, without anything you saved.
  </p>

  <h2 class="text-heading">How long we keep it</h2>
  <ul class="flex list-disc flex-col gap-1 pl-6">
    <li>
      Your saves stay until you delete them. Deleting a save, folder or reminder
      hides it everywhere, but we keep the row so it can be restored, until you
      delete your account.
    </li>
    <li>
      Deleting your account erases your account, sign-in and every row of yours
      at once. A paid plan is cancelled at the end of the period you paid for,
      with no refund.
    </li>
    <li>
      Nightly backups of our database may still hold your data after that. They
      are deleted within 30 days.
    </li>
    <li>
      Dodo Payments keeps its own payment records for as long as the law
      requires.
    </li>
  </ul>

  <h2 class="text-heading">Your controls</h2>
  <ul class="flex list-disc flex-col gap-1 pl-6">
    <li>Download everything as JSON or CSV in Settings.</li>
    <li>
      Delete your account in the apps, or at
      <a href="{base}/delete-account" class="underline">the delete account page</a>.
    </li>
    <li>Turn usage data off in Settings.</li>
  </ul>

  <h2 class="text-heading">Contact</h2>
  <p>
    Questions or requests:
    <a href="mailto:support@snipple.caygnus.com" class="underline">support@snipple.caygnus.com</a>.
  </p>
</LegalArticle>
