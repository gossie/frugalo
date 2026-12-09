import type { Account, SavingPlan } from "./model";

export function createAccount(name: string): Promise<Account> {
    return fetch("/api/accounts", {
        method: "POST",
        body: JSON.stringify({
            name: name
        })
    })
    .then(response => response.json())
    .catch(console.error)
}

export function deleteAccount(id: number): Promise<void | Response> {
    return fetch(`/api/accounts/${id}`, {method: "DELETE"})
        .catch(console.error)
}

export function getAccount(id: number): Promise<Account> {
    return fetch(`/api/accounts/${id}`)
        .then(response => response.json())
        .catch(console.error)
}

export function updateAccount(id: number, name: string, startBalance: number, monthlySavings: number, interest: number, years: number): Promise<Account> {
    return fetch(`/api/accounts/${id}`, {
        method: "PUT",
        body: JSON.stringify({
            name: name,
            startBalance: startBalance,
            monthlySavings: monthlySavings,
            interest: interest / 100,
            years: years
        })
    })
    .then(response => response.json())
    .catch(console.error)
}

export function getAccounts(): Promise<Account[]> {
    return fetch("/api/accounts")
        .then(response => response.json())
        .catch(console.error)
}

export function calculateSavingPlan(id: number): Promise<SavingPlan> {
    return fetch(`/api/accounts/${id}/calculation`, { method: "POST" })
    .then(response => response.json())
    .catch(console.error)
}