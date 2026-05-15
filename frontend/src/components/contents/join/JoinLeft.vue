<script setup>
import { useJoinLeft } from '@/composable/joinPage/useJoinLeft';
const { joinLeftData } = useJoinLeft();
</script>

<template>
  <div v-if="joinLeftData" class="main-left" id="join-page-left">
    <div class="subscriptions-overview">
      <div class="sub-overview-header">
        <RouterLink to="/">
          <img src="/images/wip-logo.svg" alt="WIP logo"> {{ joinLeftData.brandName }}
        </RouterLink>
      </div>
      <div class="sub-price-info">
        <div class="sub-price-info-header">
          <h4>{{ joinLeftData.subPriceInfoHeader }}</h4>
        </div>
        <div class="sub-price" id="main-price">
          {{ joinLeftData.mainPrice }}<span>{{ joinLeftData.mainPricePeriod }}</span>
        </div>
        <div class="sub-price-discount" id="discount-info">
          <p><span>{{ joinLeftData.billing.annual.discountLineVisible }}</span></p>
        </div>
      </div>
    </div>
    <div class="pro-deal-card">
      <div class="pro-deal-title">
        <div class="pro-deal-info">
          <h4>{{ joinLeftData.proDealTitle }}</h4>
          <span>{{ joinLeftData.proDealPrice }}</span>
        </div>
        <p>{{ joinLeftData.proDealBilled }}</p>
      </div>
      <div class="pro-deal-benefits">
        <div class="deal-benefit-left">
          <label class="toggle">
            <input type="checkbox" id="billing-toggle">
            <span class="toggle-slider"></span>
          </label>
          <span class="save-deal">{{ joinLeftData.saveDeal }}</span>
          <p>{{ joinLeftData.dealBenefitHint }}</p>
        </div>
        <div class="deal-benefit-right">
          <p>{{ joinLeftData.dealBenefitRight }}</p>
        </div>
      </div>
    </div>

    <div class="totals">
      <div class="sub-total">
        <p>{{ joinLeftData.subTotalLabel }}</p>
        <span id="sub-total-val">{{ joinLeftData.billing.monthly.subTotalVal }}</span>
      </div>
      <div class="total-due">
        <p>{{ joinLeftData.totalDueLabel }}</p>
        <span id="total-due-val">{{ joinLeftData.billing.monthly.totalDueVal }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>