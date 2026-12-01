// Hide rejected photos keeps the Folder page where the user was working.
// With hide_rejected_photos on, a cluster whose photos are all rejected in
// Focus leaves the grid. Back on the Folder page, the cursor is on the
// cluster that followed it, not on the first cluster at the top.
import { CONFIG_TOML, expect, test } from './fixtures'
import { clusters, libraryRow, openRow, waitFolder, waitLibrary, waitReady } from './screens'

test.use({ configToml: `${CONFIG_TOML}hide_rejected_photos = true\n` })

test('a cluster rejected in full and hidden hands the cursor to the next one', async ({ app }) => {
  const { page, server, runtime } = app
  await waitLibrary(page)
  const added = await runtime.addFolderPath(server.generate('hide', 96))
  expect(await runtime.waitIdle()).toBe(true)
  const row = libraryRow(page, added.id)
  await waitReady(row)
  await openRow(row)
  await waitFolder(page, 'hide')

  const all = clusters(page)
  const before = await all.evaluateAll((els) => els.map((e) => e.getAttribute('data-cluster-id')!))
  expect(before.length, 'the generated folder has at least three clusters').toBeGreaterThanOrEqual(3)
  const [, target, next] = before

  // The list is scrolled down to the second cluster, which is chosen and opened in Focus.
  const scroller = page.getByTestId('clusters')
  await page.locator(`[data-cluster-id="${target}"]`).evaluate((el) => el.scrollIntoView({ block: 'start' }))
  const scrolled = await scroller.evaluate((el) => el.scrollTop)
  expect(scrolled, 'the list scrolls (the folder is taller than the window)').toBeGreaterThan(0)
  // Its heading: a click on a photo would open Focus at once.
  await page.locator(`[data-cluster-id="${target}"] h2`).click()
  await expect(page.locator(`[data-cluster-id="${target}"]`)).toHaveAttribute('data-active-cluster', 'true')
  await page.keyboard.press('Enter')
  await expect(page).toHaveURL(new RegExp(`/focus/${target}$`))

  // Every photo of it rejected, one after the other.
  const reject = page.getByTestId('reject-btn')
  const current = page.locator('[data-testid="rail-thumb"][aria-current="true"]')
  // Wait for Focus to show the cluster's photos (count() does not wait).
  await expect(current).toBeVisible()
  const photos = await page.getByTestId('rail-thumb').count()
  expect(photos, 'the cluster has photos to reject').toBeGreaterThan(0)
  for (let i = 0; i < photos; i++) {
    await expect(reject).toBeEnabled()
    await expect(reject).toHaveAttribute('aria-pressed', 'false')
    await page.keyboard.press('x')
    await expect(reject).toHaveAttribute('aria-pressed', 'true')
    await expect(reject, 'the reject was answered').toBeEnabled()
    if (i < photos - 1) {
      const was = await current.getAttribute('data-file-id')
      await page.keyboard.press('ArrowRight')
      await expect(current).not.toHaveAttribute('data-file-id', was!)
    }
  }

  // Every photo of the cluster is marked rejected in the rail.
  await expect(page.getByTestId('rail-thumb').filter({ has: page.locator(':scope[aria-label$="(rejected)"]') })).toHaveCount(photos)

  // Back on the Folder page: the cluster is gone and its successor is active, not the first one.
  await page.keyboard.press('Escape')
  await waitFolder(page, 'hide')
  await expect(page.locator(`[data-cluster-id="${target}"]`)).toHaveCount(0)
  await expect(page.locator('[data-active-cluster="true"]')).toHaveAttribute('data-cluster-id', next!)
  await expect(page.locator(`[data-cluster-id="${before[0]}"]`)).not.toHaveAttribute('data-active-cluster', 'true')
  // The list stays down there, with the new active cluster in view, instead of jumping to the top.
  expect(await scroller.evaluate((el) => el.scrollTop)).toBeGreaterThan(0)
  await expect(page.locator('[data-active-cluster="true"]')).toBeInViewport()
})
