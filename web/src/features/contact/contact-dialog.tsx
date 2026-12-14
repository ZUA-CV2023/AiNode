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
import { Call02Icon, Mail01Icon, QrCodeIcon } from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'

import { CONTACT_EMAIL, CONTACT_PHONE } from './constants'

type ContactDialogProps = {
  open: boolean
  onOpenChange: (open: boolean) => void
}

const contactLinkClassName =
  'hover:bg-muted/50 focus-visible:ring-ring flex items-center gap-3 rounded-lg px-3 py-2.5 transition-colors focus-visible:ring-2 focus-visible:outline-none'

export function ContactDialog(props: ContactDialogProps) {
  const { t } = useTranslation()

  return (
    <Dialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      title={t('Contact us')}
      contentClassName='sm:max-w-sm'
      contentHeight='auto'
    >
      <div className='space-y-4'>
        <div className='border-border bg-muted/20 flex flex-col items-center gap-2 rounded-xl border border-dashed px-6 py-8 text-center'>
          <HugeiconsIcon
            icon={QrCodeIcon}
            strokeWidth={1.5}
            className='text-muted-foreground/40 size-10'
            aria-hidden='true'
          />
          <p className='text-muted-foreground text-sm'>
            {t('QR code to be added')}
          </p>
        </div>

        <div className='space-y-1'>
          <a href={`mailto:${CONTACT_EMAIL}`} className={contactLinkClassName}>
            <HugeiconsIcon
              icon={Mail01Icon}
              strokeWidth={2}
              className='text-muted-foreground size-4 shrink-0'
              aria-hidden='true'
            />
            <span className='text-muted-foreground text-xs'>
              {t('Email')}
            </span>
            <span className='text-foreground ml-auto text-sm break-all'>
              {CONTACT_EMAIL}
            </span>
          </a>
          <a href={`tel:${CONTACT_PHONE}`} className={contactLinkClassName}>
            <HugeiconsIcon
              icon={Call02Icon}
              strokeWidth={2}
              className='text-muted-foreground size-4 shrink-0'
              aria-hidden='true'
            />
            <span className='text-muted-foreground text-xs'>
              {t('Phone')}
            </span>
            <span className='text-foreground ml-auto text-sm'>
              {CONTACT_PHONE}
            </span>
          </a>
        </div>
      </div>
    </Dialog>
  )
}
