import Image from 'next/image'
import type { PageContent } from '@/entities/content'
import type { Photo } from '@/shared/lib'
import { cardClass } from '@/shared/ui'

function VenueCard({ content, name }: { content: PageContent; name: 'hall' | 'cafe' }) {
	const key = `restaurant.venues.${name}`

	return (
		<div className={cardClass('surface', 'gap-2.5 rounded-lg p-[22px] md:gap-3.5 md:rounded-xl md:p-10')}>
			<h2 className='heading text-[26px] tracking-[-0.02em] md:text-[40px] md:tracking-[-0.03em]'>
				{content.text(`${key}-title`)}
			</h2>
			<p className='md:text-lg'>
				<span className='md:hidden'>{content.text(`${key}-text-mobile`)}</span>
				<span className='max-md:hidden'>{content.text(`${key}-lead`)}</span>
			</p>
			<p className='text-text-muted max-md:hidden'>{content.text(`${key}-text`)}</p>
		</div>
	)
}

function VenuePhoto({ photo }: { photo: Photo | null }) {
	return (
		<div className='relative h-[300px] overflow-hidden rounded-xl max-md:hidden'>
			{photo && (
				<Image
					src={photo.src}
					alt={photo.alt}
					fill
					sizes='(min-width: 1280px) 610px, 50vw'
					className='object-cover'
					style={{ objectPosition: photo.position }}
				/>
			)}
		</div>
	)
}

/** "Ресторан" and "Летнее кафе": a text card each; the photos are desktop-only. */
export function Venues({ content }: { content: PageContent }) {
	return (
		<section
			id='tour'
			className='max-w-page mx-auto grid w-full gap-2 px-3 pt-12 md:grid-cols-2 md:gap-3 md:px-6 md:pt-[104px]'
		>
			<VenueCard content={content} name='hall' />
			<VenueCard content={content} name='cafe' />
			<VenuePhoto photo={content.image('restaurant.hero.terrace-photo')} />
			<VenuePhoto photo={content.image('restaurant.venues.booth-photo')} />
		</section>
	)
}
