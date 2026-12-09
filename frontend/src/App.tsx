import { useEffect, useState } from 'react'
import './App.css'
import type { Account } from './model'
import AccountForm from './AccountForm'
import AccountList from './AccountList'
import { getAccounts } from './requests'

function App() {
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
    </>
  )
}

export default App
