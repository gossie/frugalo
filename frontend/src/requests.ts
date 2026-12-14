import { Configuration as AccountConfig, DefaultApi as AccountApi, type Account } from "./api/accounts";
import { Configuration as UserConfig, DefaultApi as UserApi } from "./api/user";

const userApi = new UserApi(new UserConfig({
    basePath: ""
}))

const accountApi = new AccountApi(new AccountConfig({
    basePath: ""
}))

export function login(email: string, password: string): Promise<void> {
    return userApi.login({
        loginRequest: {
            email: email,
            password: password
        }
    })
}

export function createAccount(name: string): Promise<Account> {
    return accountApi.createAccount({
        createAccountRequest: {
            name: name
        }
    })
}

export function deleteAccount(id: number): Promise<void | Response> {
    return accountApi.deleteAccounts({
        accountId: id
    })
}

export function getAccount(id: number): Promise<Account> {
    return accountApi.getAccount({
        accountId: id
    })
}

export function updateAccount(id: number, name: string, startBalance: number, monthlySavings: number, interest: number, years: number): Promise<Account> {
    return accountApi.updateAccount({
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
    return accountApi.getAccounts()
}
