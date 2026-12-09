export interface Year {
  counter: number;
  balance: string;
}

export interface SavingPlan {
  years: Year[];
}

export interface Account {
  id: number;
  name: string;
  startBalance: number;
  monthlySavings: number;
  interest: number;
  years: number;
  balance: number;
}