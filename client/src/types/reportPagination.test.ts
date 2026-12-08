import assert from "node:assert/strict"
import { test } from "node:test"
import {
  buildReportPageQuery,
  DEFAULT_REPORT_PAGE_SIZE,
  MAX_REPORT_PAGE_SIZE,
  REPORT_PAGE_SIZE_OPTIONS,
} from "./reportPagination.ts"

test("buildReportPageQuery encodes page and page_size", () => {
  assert.equal(buildReportPageQuery(2, 25), "page=2&page_size=25")
})

test("default report page size is 10", () => {
  assert.equal(DEFAULT_REPORT_PAGE_SIZE, 10)
})

test("page size options allow up to 100 items", () => {
  assert.equal(MAX_REPORT_PAGE_SIZE, 100)
  assert.deepEqual(REPORT_PAGE_SIZE_OPTIONS, ["10", "25", "50", "100"])
})