import Image from 'next/image'
import { Fragment } from 'react'
import type { PageContent } from '@/entities/content'
import { getSiteSettings } from '@/shared/api'
import { Breadcrumbs, Button, Card, cardClass, StatTile } from '@/shared/ui'

/** Pano2VR tour of the hall, served from public/tour (not a Next page, so a plain <a>). */
const TOUR_HREF = '/tour/restaurant.html'
const FACTS = ['capacity', 'cuisine', 'dance', 'wifi']
const MOBILE_PHOTOS = ['hall-photo', 'terrace-photo', 'glazed-terrace-photo']

const panorama = (
	<svg
		width={28}
		height={28}
		viewBox='0 0 24 24'
		fill='none'
		stroke='currentColor'
		strokeWidth={1.6}
		strokeLinecap='round'
		strokeLinejoin='round'
		aria-hidden='true'
	>
		<circle cx='12' cy='12' r='9' />
		<ellipse cx='12' cy='12' rx='4' ry='9' />
		<path d='M3 12h18' />
	</svg>
)

/** Intro card, photos and facts. On mobile: the intro, a photo rail and two small tiles. */
export async function Hero({ content }: { content: PageContent }) {
	const { phones } = await getSiteSettings()
	const title = content.lines('restaurant.hero.title')
	const hall = content.image('restaurant.hero.hall-photo')
	const glazedTerrace = content.image('restaurant.hero.glazed-terrace-photo')

	return (
		<section className='max-w-page mx-auto w-full px-3 pt-4 md:px-6 md:pt-8'>
			<div className='px-1.5 md:hidden'>
				<Breadcrumbs items={[{ label: 'Главная', href: '/' }, { label: 'Ресторан' }]} />
			</div>
			<div className='hidden md:block'>
				<Breadcrumbs items={[{ label: 'Главная', href: '/' }, { label: 'Ресторан и летнее кафе' }]} />
			</div>

			<div className='flex flex-col gap-2 md:grid md:grid-cols-2 md:gap-3 lg:grid-cols-4'>
				<div className='border-border bg-surface flex flex-col gap-3.5 rounded-lg border p-6 md:col-span-2 md:justify-between md:gap-6 md:rounded-xl md:p-10 lg:row-span-2'>
					<h1 className='heading text-[34px] md:text-[58px]'>
						{title.map((line, index) => (
							<Fragment key={index}>
								{index > 0 && (
									<>
										<br className='max-md:hidden' />{' '}
									</>
								)}
								{line}
							</Fragment>
						))}
					</h1>
					<p className='text-text-muted md:text-lg'>
						<span className='md:hidden'>{content.text('restaurant.hero.lead-mobile')}</span>
						<span className='max-md:hidden'>{content.text('restaurant.hero.lead')}</span>
					</p>
					<div className='flex flex-wrap gap-2 max-md:hidden'>
						<Button href={phones.restaurant.href} size='lg'>
							Позвонить
						</Button>
						<Button href='/menu' variant='outline' size='lg'>
							Меню
						</Button>
					</div>
				</div>

				{/* Mobile: photo rail */}
				<div
					role='group'
					aria-label='Фотографии'
					tabIndex={0}
					className='-mx-3 flex gap-2 overflow-x-auto px-3 md:hidden'
				>
					{MOBILE_PHOTOS.map((name, index) => {
						const photo = content.image(`restaurant.hero.${name}`)
						return (
							<div key={name} className='relative h-[220px] w-[300px] shrink-0 overflow-hidden rounded-lg'>
								{photo && (
									<Image
										src={photo.src}
										alt={photo.alt}
										fill
										sizes='300px'
										loading={index === 0 ? 'eager' : undefined}
										fetchPriority={index === 0 ? 'high' : undefined}
										className='object-cover'
										style={{ objectPosition: photo.position }}
									/>
								)}
							</div>
						)
					})}
				</div>

				{/* Desktop: photos and the panorama tile */}
				<div className='relative h-[260px] overflow-hidden rounded-xl max-md:hidden md:col-span-2'>
					{hall && (
						<Image
							src={hall.src}
							alt={hall.alt}
							fill
							fetchPriority='high'
							sizes='(min-width: 1280px) 620px, 50vw'
							className='object-cover'
							style={{ objectPosition: hall.position }}
						/>
					)}
				</div>
				<div className='relative h-[220px] overflow-hidden rounded-xl max-md:hidden'>
					{glazedTerrace && (
						<Image
							src={glazedTerrace.src}
							alt={glazedTerrace.alt}
							fill
							sizes='(min-width: 1280px) 300px, 25vw'
							className='object-cover'
							style={{ objectPosition: glazedTerrace.position }}
						/>
					)}
				</div>
				<a
					href={TOUR_HREF}
					target='_blank'
					rel='noopener'
					className={cardClass('inverse', 'h-[220px] justify-between rounded-xl p-6 max-md:hidden')}
				>
					<span className='text-accent'>{panorama}</span>
					<span className='font-display text-xl leading-[1.15] font-medium'>
						3D-панорама ↗<span className='sr-only'> (откроется в новой вкладке)</span>
					</span>
				</a>

				{/* Mobile: two tiles */}
				<div className='grid grid-cols-2 gap-2 md:hidden'>
					<Card className='rounded-sm px-4 py-3.5'>
						<span className='font-display text-xl font-medium'>{content.text('restaurant.hero.capacity-value')}</span>
						<span className='text-text-muted text-sm'>{content.text('restaurant.hero.capacity-caption-mobile')}</span>
					</Card>
					<a href={TOUR_HREF} target='_blank' rel='noopener' className={cardClass('inverse', 'rounded-sm px-4 py-3.5')}>
						<span className='font-display text-xl font-medium'>3D ↗</span>
						<span className='text-inverse-muted text-sm'>
							панорама зала<span className='sr-only'> (откроется в новой вкладке)</span>
						</span>
					</a>
				</div>
			</div>

			<ul className='mt-3 grid gap-3 max-md:hidden md:grid-cols-2 lg:grid-cols-4'>
				{FACTS.map((name) => (
					<StatTile
						key={name}
						value={content.text(`restaurant.hero.${name}-value`)}
						caption={content.text(`restaurant.hero.${name}-caption`)}
					/>
				))}
			</ul>
		</section>
	)
}
