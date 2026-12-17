

# Basket


## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **String** |  |  [optional] |
|**ident** | **String** |  |  [optional] |
|**complete** | **Boolean** |  |  [optional] |
|**email** | **String** |  |  [optional] |
|**username** | **String** |  |  [optional] |
|**coupons** | [**List&lt;Coupon&gt;**](Coupon.md) |  |  [optional] |
|**giftcards** | [**List&lt;GiftCard&gt;**](GiftCard.md) |  |  [optional] |
|**creatorCode** | **String** | The creator code is used to share a percentage of the payment with another party. See more about creator codes at https://docs.tebex.io/creators/tebex-control-panel/engagement/creator-codes |  [optional] |
|**cancelUrl** | **String** |  |  [optional] |
|**completeUrl** | **String** |  |  [optional] |
|**completeAutoRedirect** | **Boolean** |  |  [optional] |
|**country** | **String** | A two-character country code |  [optional] |
|**ip** | **String** |  |  [optional] |
|**usernameId** | **Integer** |  |  [optional] |
|**basePrice** | **Float** |  |  [optional] |
|**salesTax** | **Float** |  |  [optional] |
|**totalPrice** | **Float** |  |  [optional] |
|**currency** | **String** | A 3 character currency code |  [optional] |
|**packages** | [**List&lt;BasketPackage&gt;**](BasketPackage.md) |  |  [optional] |
|**custom** | **Object** |  |  [optional] |
|**links** | [**BasketLinks**](BasketLinks.md) |  |  [optional] |
|**milestoneSummary** | [**BasketMilestoneSummary**](BasketMilestoneSummary.md) | Only returned by &#x60;getBasket&#x60;, when the basket has a player and the store has an active Milestones program. |  [optional] |



