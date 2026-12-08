'use client'

import { useSiteSettings } from '@/shared/config'
import { AppLink } from '@/shared/ui'

export function DishPhoneOrderNotice() {
	const { restaurant } = useSiteSettings().phones

	return (
		<p className='text-text-muted text-sm'>
			<span className='block'>Онлайн продажа не доступна.</span>
			Звоните по номеру{' '}
			<AppLink href={restaurant.href} className='tap-area text-text inline-block underline underline-offset-2'>
				{restaurant.display}
			</AppLink>
			.
		</p>
	)
}
