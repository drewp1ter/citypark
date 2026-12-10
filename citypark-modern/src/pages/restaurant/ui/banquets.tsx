import type { PageContent } from '@/entities/content'
import { cardClass } from '@/shared/ui'

const BANQUET_TYPES = ['wedding', 'anniversary', 'corporate']

/** Banquets: one short lime card on mobile, three cards (wedding, anniversary, corporate) on desktop. */
export function Banquets({ content }: { content: PageContent }) {
	const heading = content.text('restaurant.banquets.heading')

	return (
		<section className='max-w-page mx-auto w-full px-3 pt-2 md:px-6 md:pt-[104px]'>
			<h2 className='heading mb-7 text-[52px] max-md:hidden'>{heading}</h2>

			<div className={cardClass('accent', 'gap-1.5 rounded-lg p-[22px] md:hidden')}>
				<h2 className='heading text-[26px] tracking-[-0.02em]'>{heading}</h2>
				<p>{content.text('restaurant.banquets.text-mobile')}</p>
			</div>

			<div className='grid gap-3 max-md:hidden md:grid-cols-3'>
				{BANQUET_TYPES.map((name) => (
					<div
						key={name}
						className={cardClass(
							name === 'wedding' ? 'accent' : 'surface',
							'min-h-[220px] justify-between rounded-xl p-8'
						)}
					>
						<span className='font-display text-[26px] font-medium'>
							{content.text(`restaurant.banquets.${name}-title`)}
						</span>
						<span className={name === 'wedding' ? undefined : 'text-text-muted'}>
							{content.text(`restaurant.banquets.${name}-text`)}
						</span>
					</div>
				))}
			</div>
		</section>
	)
}
