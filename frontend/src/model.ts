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
  balance: number;
}