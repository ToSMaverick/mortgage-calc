<script lang="ts">
  import { onMount } from 'svelte';
  import { type AmortizationEntry, CalculatorService } from '../bindings/mortgage-calculator-wails';

  // Svelte 5 Runes
  let propertyValue = $state(300000);
  let downPayment = $state(60000);
  let interestRate = $state(5.5);
  let loanTermYears = $state(30);
  let propertyTaxAnnual = $state(3000);
  let homeInsuranceAnnual = $state(1200);
  let pmiRate = $state(0.5);
  let hoaMonthly = $state(0);

  let showAmortization = $state(false);
  let numPaymentsToShow = $state(12);
  let isDark = $state(false);

  let payment = $state({
    principal_interest: 0,
    property_tax: 0,
    home_insurance: 0,
    pmi: 0,
    hoa: 0,
    total_monthly: 0
  });

  let stats = $state({
    ltv: 0,
    totalCost: 0,
    totalInterest: 0
  });

  let amortizationSchedule = $state<AmortizationEntry[]>([]);

  // Reactive calculations
  $effect(() => {
    if (downPayment > propertyValue) {
      downPayment = propertyValue;
    }
    
    const inputs = {
      property_value: propertyValue,
      down_payment: downPayment,
      loan_amount: propertyValue - downPayment,
      interest_rate: interestRate,
      loan_term_years: loanTermYears,
      property_tax_annual: propertyTaxAnnual,
      home_insurance_annual: homeInsuranceAnnual,
      pmi_rate: pmiRate,
      hoa_monthly: hoaMonthly
    };

    CalculatorService.CalculatePayment(inputs).then(res => {
      payment = res;
      CalculatorService.CalculateTotalCost(res.principal_interest, loanTermYears).then(totalCost => {
        stats.totalCost = totalCost;
        stats.totalInterest = totalCost - inputs.loan_amount;
      });
    });

    CalculatorService.CalculateLtv(propertyValue, inputs.loan_amount).then(res => {
      stats.ltv = res;
    });

    if (showAmortization) {
      CalculatorService.GenerateAmortizationSchedule(inputs.loan_amount, interestRate, loanTermYears).then(res => {
        amortizationSchedule = res;
      });
    }
  });

  // Sync theme with document root
  $effect(() => {
    if (isDark) {
      document.documentElement.classList.add('dark-theme');
    } else {
      document.documentElement.classList.remove('dark-theme');
    }
  });

  onMount(() => {
    // Detect dark mode
    isDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
  });

  function formatCurrency(val: number) {
    return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(val);
  }
</script>

<div class="min-h-screen p-8">
  <header class="flex justify-between items-center mb-8 border-b-2 border-[var(--accent-color)] pb-4">
    <h1 class="text-3xl font-bold">Mortgage Calculator (Wails v3)</h1>
    <label class="flex items-center gap-2 cursor-pointer">
      <input type="checkbox" bind:checked={isDark} class="w-4 h-4" />
      <span class="font-medium">Dark Mode</span>
    </label>
  </header>

  <main class="grid grid-cols-1 md:grid-cols-2 gap-10">
    <!-- Inputs Section -->
    <section class="bg-[var(--card-bg)] p-6 rounded-xl shadow-lg space-y-6">
      <h2 class="text-xl font-semibold mb-4">Loan Information</h2>
      
      <div class="space-y-4">
        <label class="block">
          <span class="block font-medium mb-1">Property Value: {formatCurrency(propertyValue)}</span>
          <input type="range" min="50000" max="2000000" step="5000" bind:value={propertyValue} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>

        <label class="block">
          <span class="block font-medium mb-1">Down Payment: {formatCurrency(downPayment)}</span>
          <input type="range" min="0" max={propertyValue} step="1000" bind:value={downPayment} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>

        <div class="text-sm text-[var(--secondary-text)]">
          Down Payment: {(downPayment / propertyValue * 100).toFixed(1)}% | 
          Loan Amount: {formatCurrency(propertyValue - downPayment)}
        </div>

        <label class="block">
          <span class="block font-medium mb-1">Interest Rate: {interestRate.toFixed(3)}%</span>
          <input type="range" min="0" max="15" step="0.125" bind:value={interestRate} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>

        <label class="block">
          <span class="block font-medium mb-1">Loan Term: {loanTermYears} years</span>
          <input type="range" min="1" max="40" step="1" bind:value={loanTermYears} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>
      </div>

      <h2 class="text-xl font-semibold mt-8 mb-4">Additional Costs</h2>
      <div class="space-y-4">
        <label class="block">
          <span class="block font-medium mb-1">Property Tax ($/yr): {formatCurrency(propertyTaxAnnual)}</span>
          <input type="range" min="0" max="20000" step="100" bind:value={propertyTaxAnnual} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>

        <label class="block">
          <span class="block font-medium mb-1">Home Insurance ($/yr): {formatCurrency(homeInsuranceAnnual)}</span>
          <input type="range" min="0" max="5000" step="50" bind:value={homeInsuranceAnnual} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>

        <label class="block">
          <span class="block font-medium mb-1">PMI Rate: {pmiRate.toFixed(2)}%</span>
          <input type="range" min="0" max="2" step="0.01" bind:value={pmiRate} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>

        <label class="block">
          <span class="block font-medium mb-1">HOA Fees ($/mo): {formatCurrency(hoaMonthly)}</span>
          <input type="range" min="0" max="1000" step="10" bind:value={hoaMonthly} class="w-full h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        </label>
      </div>
    </section>

    <!-- Results Section -->
    <section class="bg-[var(--card-bg)] p-6 rounded-xl shadow-lg space-y-6">
      <h2 class="text-xl font-semibold mb-4">Monthly Payment Breakdown</h2>
      
      <div class="bg-[var(--accent-color)] bg-opacity-10 p-6 rounded-lg text-center">
        <div class="text-[var(--secondary-text)] text-sm mb-1">Total Monthly Payment</div>
        <div class="text-4xl font-bold text-[var(--success-color)]">{formatCurrency(payment.total_monthly)}</div>
      </div>

      <div class="space-y-3">
        <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
          <span class="text-[var(--secondary-text)]">Principal & Interest</span>
          <span class="font-bold">{formatCurrency(payment.principal_interest)}</span>
        </div>
        <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
          <span class="text-[var(--secondary-text)]">Property Tax</span>
          <span class="font-bold">{formatCurrency(payment.property_tax)}</span>
        </div>
        <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
          <span class="text-[var(--secondary-text)]">Home Insurance</span>
          <span class="font-bold">{formatCurrency(payment.home_insurance)}</span>
        </div>
        {#if payment.pmi > 0}
          <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
            <span class="text-[var(--secondary-text)]">PMI</span>
            <span class="font-bold">{formatCurrency(payment.pmi)}</span>
          </div>
        {/if}
        {#if payment.hoa > 0}
          <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
            <span class="text-[var(--secondary-text)]">HOA Fees</span>
            <span class="font-bold">{formatCurrency(payment.hoa)}</span>
          </div>
        {/if}
      </div>

      <hr class="border-[var(--border-color)] my-6" />

      <h2 class="text-xl font-semibold mb-4">Loan Statistics</h2>
      <div class="space-y-3">
        <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
          <span class="text-[var(--secondary-text)]">LTV Ratio</span>
          <span class="font-bold">{stats.ltv.toFixed(1)}%</span>
        </div>
        <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
          <span class="text-[var(--secondary-text)]">Total Loan Cost</span>
          <span class="font-bold">{formatCurrency(stats.totalCost)}</span>
        </div>
        <div class="flex justify-between border-b border-[var(--border-color)] pb-2">
          <span class="text-[var(--secondary-text)]">Total Interest Paid</span>
          <span class="font-bold">{formatCurrency(stats.totalInterest)}</span>
        </div>
      </div>

      <button 
        onclick={() => showAmortization = !showAmortization}
        class="w-full mt-6 py-3 bg-[var(--accent-color)] text-white font-bold rounded-lg hover:opacity-90 transition-opacity"
      >
        {showAmortization ? 'Hide' : 'Show'} Amortization Schedule
      </button>
    </section>
  </main>

  {#if showAmortization}
    <section class="mt-10 bg-[var(--card-bg)] p-6 rounded-xl shadow-lg">
      <h2 class="text-xl font-semibold mb-6">Amortization Schedule</h2>
      
      <div class="flex items-center gap-4 mb-6">
        <span>Number of payments:</span>
        <input type="range" min="1" max="480" bind:value={numPaymentsToShow} class="w-48 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer" />
        <span class="font-bold">{numPaymentsToShow}</span>
      </div>

      <div class="overflow-x-auto max-h-96">
        <table class="w-full text-left border-collapse">
          <thead class="sticky top-0 bg-[var(--card-bg)] shadow-sm">
            <tr>
              <th class="p-3 border-b border-[var(--border-color)] font-bold">Pmt #</th>
              <th class="p-3 border-b border-[var(--border-color)] font-bold">Payment</th>
              <th class="p-3 border-b border-[var(--border-color)] font-bold">Principal</th>
              <th class="p-3 border-b border-[var(--border-color)] font-bold">Interest</th>
              <th class="p-3 border-b border-[var(--border-color)] font-bold">Balance</th>
            </tr>
          </thead>
          <tbody>
            {#each amortizationSchedule.slice(0, numPaymentsToShow) as entry}
              <tr class="hover:bg-gray-50 dark:hover:bg-gray-800 transition-colors">
                <td class="p-3 border-b border-[var(--border-color)]">{entry.payment_number}</td>
                <td class="p-3 border-b border-[var(--border-color)]">{formatCurrency(entry.payment_amount)}</td>
                <td class="p-3 border-b border-[var(--border-color)]">{formatCurrency(entry.principal_payment)}</td>
                <td class="p-3 border-b border-[var(--border-color)]">{formatCurrency(entry.interest_payment)}</td>
                <td class="p-3 border-b border-[var(--border-color)]">{formatCurrency(entry.remaining_balance)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>
  {/if}
</div>

<style>
  /* Base Tailwind styles are already imported in main.ts */
</style>
