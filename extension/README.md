# WebForm Draft Filler extension

This is a standalone Chrome Manifest V3 extension. It inspects the active page
only after you ask, stores profiles and drafts in the browser's local IndexedDB,
and fills mapped fields only after confirmation. It never submits a website
form.

## Development

```sh
npm ci
npm test
npm run build
```

## CI and Chrome Web Store releases

Pull requests and pushes to `main` run extension tests, `npm audit`, and a
production build as part of the repository CI. CI also uploads a
`chrome-extension-package` ZIP artifact for manual testing.

The separate **Chrome extension release** workflow is manual. Run it from
`main` with **Publish to store** left off to build/download a package without
contacting the store. To submit an update:

1. Increment `version` in `public/manifest.json`, merge the change, and create
   a matching `extension-vX.Y.Z` Git tag.
2. In GitHub, create a `chrome-web-store` environment. Configure required
   reviewers there if you want an approval pause before publication.
3. Add these environment secrets: `CWS_CLIENT_ID`, `CWS_CLIENT_SECRET`,
   `CWS_REFRESH_TOKEN`, `CWS_PUBLISHER_ID`, and `CWS_EXTENSION_ID`.
4. Configure the Google Chrome Web Store API and an OAuth refresh token with
   the `https://www.googleapis.com/auth/chromewebstore` scope. Dispatch the
   release workflow from the matching tag and turn **Publish to store** on.

The publishing job verifies that the tag matches the manifest version,
uploads the ZIP, and submits it for Chrome Web Store review. It does not skip
review, and Chrome must approve the submission before an update is published.
The API cannot create a new store listing: publish the first version and
complete the Store listing/privacy setup manually in the Developer Dashboard.

See Google's [Chrome Web Store API guide](https://developer.chrome.com/docs/webstore/using-api)
for current publisher/API setup requirements.

In Chrome, open `chrome://extensions`, enable **Developer mode**, choose **Load
unpacked**, and select `extension/dist` after building.

## Debugging in Chrome

After rebuilding, select **Reload** for the unpacked extension in
`chrome://extensions`. Open a regular website in the same browser window, then
click the extension icon and choose **Inspect this page**. The side panel uses
the currently active tab in that window; Chrome browser pages such as
`chrome://extensions` cannot be inspected.

To see diagnostics, open `chrome://extensions` and click **service worker →
Inspect** for this extension. To debug the side-panel UI, open the panel,
right-click inside it, and choose **Inspect**. The background console logs the
active tab ID and origin (not its form values), plus request failures.

The extension asks only for `activeTab`, `scripting`, `storage`, and `sidePanel`
permissions. It does not have a server, cloud sync, broad host access, or access
to the user's regular WebForm SQLite database.

## Using the first version

1. Open a regular `http` or `https` form page, click the extension icon, then
   choose **Inspect this page**. Only visible controls in the current form tab
   are scanned; open another form tab and inspect again to merge its fields
   into the same profile.
2. Review the discovered fields and their editable keys/labels/required hints.
   Select controls display the page's option labels while keeping their actual
   option values for filling. Password, actual hidden-input, and
   sensitive-looking fields are excluded.
3. Give the profile a name and choose **Save draft**. Field edits are
   autosaved after a short pause once the profile has a name.
4. On each form tab, choose **Fill page** and confirm. Only fields from the
   currently inspected tab are filled. Review the results and the website form
   yourself before submitting.
5. To transfer data, export a versioned JSON file. The recipient can import it
   into a profile and map those values to an inspected form.

Inspection uses the current values of supported visible controls as initial
draft values. Hidden HTML inputs, password controls, and sensitive-looking
fields are not captured. When a file is already selected in a visible form
control, inspection can copy its contents into the profile (up to 10 MB per
file field). Save the profile to persist the file in local IndexedDB. You can
choose a replacement file in the extension panel; it takes precedence over the
page-captured file until you revert or remove it. Filling attempts to apply the
saved file to the current page, but some websites may require you to select it
manually.

Local drafts, including saved file contents, are not encrypted. JSON exports
contain field values only and deliberately omit files. Keep profiles and
exports private and delete them when no longer needed.

## Current limitations

- Required-field detection is heuristic and editable.
- Templates use the origin, page path, and a form-control signature to guard
  against filling a changed page. Reinspect when page fields change.
- Custom widgets, cross-origin frames, shadow DOM controls, and multi-page
  workflows are outside the first version.
- Inspection only reads values from controls visible on the current form tab;
  revisit and inspect each tab to add its fields. Existing draft values are
  preserved when a tab is rescanned.
