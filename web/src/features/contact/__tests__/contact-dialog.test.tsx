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
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'

import { ContactButton } from '../contact-button'
import { CONTACT_EMAIL, CONTACT_PHONE, CONTACT_QR_IMAGE } from '../constants'

async function openContactDialog() {
  const user = userEvent.setup()
  render(<ContactButton />)
  await user.click(screen.getByRole('button', { name: 'Contact us' }))
  return { user, dialog: screen.getByRole('dialog') }
}

it('opens the contact dialog with the QR placeholder and contact links', async () => {
  const { dialog } = await openContactDialog()

  expect(within(dialog).getByText('QR code to be added')).toBeInTheDocument()
  expect(within(dialog).getByText('Email')).toBeInTheDocument()
  expect(within(dialog).getByText('Phone')).toBeInTheDocument()

  expect(
    within(dialog).getByRole('link', { name: new RegExp(CONTACT_EMAIL) })
  ).toHaveAttribute('href', `mailto:${CONTACT_EMAIL}`)
  expect(
    within(dialog).getByRole('link', { name: new RegExp(CONTACT_PHONE) })
  ).toHaveAttribute('href', `tel:${CONTACT_PHONE}`)

  // The placeholder stays image-free until the official QR code is dropped in.
  expect(within(dialog).queryByRole('img')).not.toBeInTheDocument()
  expect(CONTACT_QR_IMAGE).toBe('/contact-qr.png')
})

it('closes the contact dialog with the close button', async () => {
  const { user } = await openContactDialog()

  await user.click(screen.getByRole('button', { name: /close/i }))

  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})

it('closes the contact dialog with Escape', async () => {
  const { user } = await openContactDialog()

  await user.keyboard('{Escape}')

  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})

it('closes the contact dialog when the overlay is clicked', async () => {
  const { user } = await openContactDialog()

  const overlay = document.querySelector('[data-slot="dialog-overlay"]')
  expect(overlay).not.toBeNull()
  await user.click(overlay as HTMLElement)

  expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
})
