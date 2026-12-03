import { useEffect, useState } from 'react'
import './App.css'
import SavingForm from './SavingForm'
import SavingPlanTable from './SavingPlanTable'
import type { Account, SavingPlan } from './model'
import AccountForm from './AccountForm'
import AccountList from './AccountList'
import { getAccounts } from './requests'

function App() {
  const [savingPlan, setSavingPlan] = useState<SavingPlan>()
  const [accounts, setAccounts] = useState<Account[]>([])

  const loadAccounts = () => {
    getAccounts()
      .then(setAccounts)
  }

  useEffect(() => loadAccounts(), [])

  return (
    <>
      <AccountForm onAccountCreation={loadAccounts}/>
      <AccountList accounts={accounts} onAccountDeletion={loadAccounts} />
      <br />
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
