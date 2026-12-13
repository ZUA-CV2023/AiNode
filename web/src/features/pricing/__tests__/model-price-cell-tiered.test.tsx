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
import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'

import { ModelPriceCell } from '../components/model-price-cell'
import type { PricingModel } from '../types'

function pricingModel(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 0,
    model_name: 'tiered-model',
    quota_type: 0,
    completion_ratio: 1,
    enable_groups: [],
    ...overrides,
  }
}

it('shows expression pricing instead of the 37.5 fallback ratio for tiered models', () => {
  render(
    <ModelPriceCell
      model={pricingModel({ billing_mode: 'tiered_expr', model_ratio: 37.5 })}
    />
  )

  expect(screen.getByText('Expression pricing')).toBeInTheDocument()
  expect(screen.queryByText(/\$75/)).not.toBeInTheDocument()
})

it('shows expression pricing when a tiered model has no ratio at all', () => {
  render(
    <ModelPriceCell
      model={pricingModel({ billing_mode: 'tiered_expr' })}
    />
  )

  expect(screen.getByText('Expression pricing')).toBeInTheDocument()
  expect(screen.queryByText('Unset price')).not.toBeInTheDocument()
})

it('keeps the configured ratio price for ratio-billed models', () => {
  render(<ModelPriceCell model={pricingModel({ model_ratio: 1 })} />)

  expect(screen.getByText('Input')).toBeInTheDocument()
  expect(screen.queryByText('Expression pricing')).not.toBeInTheDocument()
})
