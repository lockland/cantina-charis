import assert from "node:assert/strict"
import { test } from "node:test"
import { buildReportPageQuery, DEFAULT_REPORT_PAGE_SIZE } from "./reportPagination.ts"

test("buildReportPageQuery encodes page and page_size", () => {
  assert.equal(buildReportPageQuery(2, 25), "page=2&page_size=25")
})

test("default report page size is 10", () => {
  assert.equal(DEFAULT_REPORT_PAGE_SIZE, 10)
})