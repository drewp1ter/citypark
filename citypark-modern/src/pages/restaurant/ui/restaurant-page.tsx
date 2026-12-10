import { getPageContent } from '@/entities/content'
import { Banquets } from './banquets'
import { Hero } from './hero'
import { Venues } from './venues'

export async function RestaurantPage() {
	const content = await getPageContent('restaurant')

	return (
		<main>
			<Hero content={content} />
			<Venues content={content} />
			<Banquets content={content} />
		</main>
	)
}
