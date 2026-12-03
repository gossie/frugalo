import { useState } from 'react'
import './App.css'
import SavingForm from './SavingForm'
import SavingPlanTable from './SavingPlanTable'

interface Year {
  counter: number
  balance: number
}

interface SavingPlan {
  years: Year[]
}

function App() {
  const [savingPlan, setSavingPlan] = useState<SavingPlan>()

  return (
    <>
      <section id="center">
        <SavingForm onCalculate={setSavingPlan} />
      </section>
      {
        savingPlan && <SavingPlanTable savingPlan={savingPlan} />
      }
    </>
  )
}

export default App
