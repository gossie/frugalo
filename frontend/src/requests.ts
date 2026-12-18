import { Configuration as AccountConfig, DefaultApi as AccountApi, type Account, type ResponseContext, type RetirementPhase, AccountType } from "./api/accounts";
import { Configuration as UserConfig, DefaultApi as UserApi } from "./api/user";
import { navigateTo } from "./navigation";

const userApi = new UserApi(new UserConfig({
    basePath: ""
}))

const accountApi = new AccountApi(new AccountConfig({
    basePath: ""
}))
    .withMiddleware({
        post: (ctx:ResponseContext) => {
            if (ctx.response.status === 401) {
                return new Promise(() => navigateTo("/"))
            }
            return Promise.resolve()
        },
    })

export function register(email: string, password: string, passwordConfirm: string): Promise<void> {
    return userApi.register({
        registerRequest: {
            email: email,
            password: password, 
            passwordConfirm: passwordConfirm
        }
    })
}

export function login(email: string, password: string): Promise<void> {
    return userApi.login({
        loginRequest: {
            email: email,
            password: password
        }
    })
}

export function logout(): Promise<void> {
    return userApi.logout()
}

export function createAccount(name: string, type: AccountType): Promise<Account> {
    return accountApi.createAccount({
        createAccountRequest: {
            name: name,
            accountType: type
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

export function getRetirementPhase(): Promise<RetirementPhase> {
    return accountApi.getRetirementPhase()
}

export function updateRetirementPhase(monthlyAmount: number, retirementYears: number, monthlyPension: number, yearsWithoutPension: number): Promise<RetirementPhase> {
    return accountApi.updateRetirementPhase({
        retirementPhaseRequest: {
            monthlyAmount,
            retirementYears,
            monthlyPension, 
            yearsWithoutPension
        }
    })
}
