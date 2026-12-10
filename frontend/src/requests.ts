import { Configuration, DefaultApi, type Account } from "./api/openapi";

const api = new DefaultApi(new Configuration({
    basePath: ""
}))

export function createAccount(name: string): Promise<Account> {
    return api.createAccount({
        createAccountRequest: {
            name: name
        }
    })
}

export function deleteAccount(id: number): Promise<void | Response> {
    return api.deleteAccounts({
        accountId: id
    })
}

export function getAccount(id: number): Promise<Account> {
    return api.getAccount({
        accountId: id
    })
}

export function updateAccount(id: number, name: string, startBalance: number, monthlySavings: number, interest: number, years: number): Promise<Account> {
    return api.updateAccount({
        accountId: id,
        accountChangeRequest: {
            name,
            startBalance,
            monthlySavings,
            interest, years
        }
    })
}

export function getAccounts(): Promise<Account[]> {
    return api.getAccounts()
}

// export function calculateSavingPlan(id: number): Promise<SavingPlan> {
//     return fetch(`/api/accounts/${id}/calculation`, { method: "POST" })
//     .then(response => response.json())
//     .catch(console.error)
// }