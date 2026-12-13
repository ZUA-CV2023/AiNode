/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { expect, it } from 'vitest'

import { getSyncPriceKind } from '../models/upstream-ratio-sync-helpers'

it('treats an expression-billed model without an expression as unset, not 37.5', () => {
  expect(
    getSyncPriceKind({
      billing_mode: 'tiered_expr',
      model_ratio: 37.5,
      completion_ratio: 1,
    })
  ).toBe('unset')
})

it('treats an expression-billed model with an expression as expression pricing', () => {
  expect(
    getSyncPriceKind({
      billing_mode: 'tiered_expr',
      billing_expr: 'tier("base", u("seconds") * 0.3)',
      model_ratio: 37.5,
    })
  ).toBe('expression')
})

it('keeps ratio pricing for a plain ratio-billed model', () => {
  expect(getSyncPriceKind({ model_ratio: 1 })).toBe('token')
})
