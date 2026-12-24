# Mortgage Calculator

A multi-framework comparison repository implementing the same mortgage calculation domain across independent desktop and terminal applications.

## Mortgage Domain

**Property Value**:
The purchase price or appraised value of the home.
_Avoid_: Home price, house value, purchase amount

**Down Payment**:
The upfront cash contribution paid toward the Property Value at purchase.
_Avoid_: Deposit, initial payment

**Loan Amount**:
The borrowed principal calculated as `Property Value - Down Payment`.
_Avoid_: Mortgage principal, financed amount, principal balance (for initial loan size)

**Interest Rate**:
The annual nominal percentage rate (APR) charged on the Loan Amount.
_Avoid_: APR, mortgage rate, monthly rate

**Loan Term**:
The repayment duration of the loan in years.
_Avoid_: Mortgage length, duration, amortization period

**Principal & Interest (P&I)**:
The fixed monthly payment covering scheduled principal reduction and monthly interest on the Loan Amount.
_Avoid_: Base payment, monthly mortgage

**Loan-to-Value (LTV)**:
The ratio of Loan Amount to Property Value expressed as a percentage (`Loan Amount / Property Value * 100`).
_Avoid_: Equity ratio, financing ratio

**Private Mortgage Insurance (PMI)**:
An additional monthly insurance charge applied when LTV exceeds 80%, calculated from the Loan Amount and annual PMI rate.
_Avoid_: Mortgage insurance, lender insurance

**Property Tax**:
The annual real estate tax associated with the property, divided by 12 in the monthly payment breakdown.
_Avoid_: Real estate tax, municipal tax

**Home Insurance**:
The annual homeowners insurance premium, divided by 12 in the monthly payment breakdown.
_Avoid_: Hazard insurance, property insurance

**HOA Fee**:
A recurring monthly Homeowners Association fee included directly in the monthly payment breakdown.
_Avoid_: Condo fee, maintenance fee, association dues

**Total Monthly Payment**:
The sum of Principal & Interest, monthly Property Tax, monthly Home Insurance, monthly PMI (when applicable), and HOA Fee.
_Avoid_: All-in payment, monthly total

**Total Loan Cost**:
The sum of all Principal & Interest payments over the Loan Term, excluding Property Tax, Home Insurance, PMI, HOA Fee, and Down Payment.
_Avoid_: Total cost, lifetime cost

**Total Interest**:
The cumulative interest paid over the Loan Term, equal to `Total Loan Cost - Loan Amount`.
_Avoid_: Total Interest Paid, lifetime interest

**Amortization Schedule**:
The month-by-month repayment table listing payment number, payment amount, principal portion, interest portion, and remaining balance over the Loan Term.
_Avoid_: Payment schedule, payoff table

## Repository Concepts

**Framework Implementation**:
A self-contained top-level application directory demonstrating one UI or TUI framework against the shared mortgage domain.
_Avoid_: Port, demo, sample, subproject

**Feature Parity Baseline**:
The shared user-facing capability set expected of each desktop Framework Implementation: all mortgage inputs (Property Value, Down Payment, Interest Rate, Loan Term, Property Tax, Home Insurance, PMI, HOA), Monthly Payment Breakdown, Loan Statistics (LTV, Total Loan Cost, Total Interest), toggleable Amortization Schedule, Light/Dark theme toggle, and—for Rust implementations—the CLI mode.
_Avoid_: Full parity, standard features, MVP
