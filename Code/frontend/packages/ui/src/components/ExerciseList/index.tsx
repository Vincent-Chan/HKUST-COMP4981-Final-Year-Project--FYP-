import { CircleCheckBig, CircleDashed, Dices, CircleAlert } from 'lucide-react'
import { ExerciseSummary } from '@paice/types/exercise'
// import Link from 'next/link'
import Paice from '@paice/services/client'
import { RandomExercise } from './random_exercise'

export function StudentExerciseSummary({ exercise, randomized }: { exercise: ExerciseSummary, randomized: boolean }) {
	let difficultyColor = 'bg-gray-500'
	switch (exercise.difficulty) {
		case 'Easy':
			difficultyColor = 'bg-lime-600'
			break
		case 'Medium':
			difficultyColor = 'bg-orange-400'
			break
		case 'Hard':
			difficultyColor = 'bg-red-500'
			break
	}
	let icon = <div className='shrink-0 ml-2 h-6 w-6' />
	if (exercise.status === 'solved') {
		icon = <CircleCheckBig className='shrink-0 ml-2 stroke-green-700 h-6 w-6' />
	}
	else if (exercise.status === 'attempted') {
		icon = <CircleDashed className='shrink-0 ml-2 stroke-yellow-500 h-6 w-6' />
	}
	if (randomized) {
		icon = <Dices className='shrink-0 ml-2 stroke-black h-6 w-6' />
	}
	return (<a href={`/exercise/${exercise.id}`} className={`flex justify-between bg-white shadow-lg rounded-lg m-2 py-1 transition-all duration-150 ease-linear hover:bg-gray-200 ${randomized ? 'max-w-[calc(100%-3rem)] grow' : ''}`}>
		<div className='flex my-1 items-center max-w-[calc(100%-10rem)]'>
			{icon}
			<div className='ml-2 truncate'>{exercise.id}. {exercise.title}</div>
			<div className='truncate shrink-0 w-36 rounded-lg bg-gray-100 mx-2 p-0.5 text-center text-black px-2'>
				{exercise.topic}
			</div>
		</div>
		<div className='flex my-1 items-center'>
			{exercise.reported &&
				<CircleAlert className='stroke-orange-500 w-6 h-6' />
			}
			<div className={`w-24 rounded-lg ${difficultyColor} mx-2 p-0.5 text-center text-white border-2 border-transparent`}>
				{exercise.difficulty}
			</div>
		</div>
	</a>)
}

export default async function ExerciseList() {
	const exercises: ExerciseSummary[] = await Paice.getExerciseList()
	return (
		<div className='flex flex-col h-96'>
			<RandomExercise candidates={exercises.filter(ex => ex.status != 'solved')} />
			<div className='flex flex-col overflow-y-auto relative'>
				{
					exercises.map(exercise => <StudentExerciseSummary key={exercise.id} exercise={exercise} randomized={false} />)
				}
			</div>
		</div>
	)
}