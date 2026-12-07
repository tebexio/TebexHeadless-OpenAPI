# Package

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | The package&#39;s numeric ID. For external packages this is synthetic; use &#x60;ident&#x60; instead. | [optional] 
**Name** | Pointer to **string** |  | [optional] 
**Description** | Pointer to **string** |  | [optional] 
**Image** | Pointer to **string** |  | [optional] 
**Type** | Pointer to **string** |  | [optional] 
**Category** | Pointer to [**PackageCategory**](PackageCategory.md) |  | [optional] 
**BasePrice** | Pointer to **float32** |  | [optional] 
**SalesTax** | Pointer to **float32** |  | [optional] 
**TotalPrice** | Pointer to **float32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**ProratePrice** | Pointer to **float32** | If this package is part of a tiered category, this is the difference on upgrade pricing from the current active tier. | [optional] 
**Discount** | Pointer to **float32** |  | [optional] 
**DisableQuantity** | Pointer to **bool** |  | [optional] 
**DisableGifting** | Pointer to **bool** |  | [optional] 
**ExpirationDate** | Pointer to **time.Time** |  | [optional] 
**Media** | Pointer to [**[]PackageMedia**](PackageMedia.md) |  | [optional] 
**Order** | Pointer to **int32** |  | [optional] 
**Slug** | Pointer to **string** |  | [optional] 
**UserLimit** | Pointer to **int32** |  | [optional] 
**CreatorMetaData** | Pointer to **map[string]interface{}** |  | [optional] 
**Options** | Pointer to **[]string** |  | [optional] 
**Variables** | Pointer to **[]string** |  | [optional] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] 
**UpdatedAt** | Pointer to **time.Time** |  | [optional] 
**Ident** | Pointer to **string** | The package&#39;s string identifier, returned on every package (standard, dynamic and external). Treat it as an opaque string: store it and send it back as-is to &#x60;getPackage&#x60; and &#x60;addBasketPackage&#x60;; don&#39;t build or parse it.  It has the form &#x60;{prefix}_{categoryId}_{id}&#x60;, where &#x60;prefix&#x60; is &#x60;pkg&#x60; (standard), &#x60;dyn&#x60; (dynamic, numeric id) or &#x60;ext&#x60; (external, e.g. &#x60;ext_10_{asset-uuid}&#x60; for INTRACT, with the provider&#39;s identifier URL-encoded). | [optional] 
**MilestoneStatus** | Pointer to **NullableString** | The package&#39;s state in the store&#39;s Milestones program for the requesting player. Null when the package is not a reward in the active program (or there is no active program). Not returned on dynamic or external packages.  - &#x60;locked&#x60;: the player has not reached the reward&#39;s milestone. A locked &#x60;exclusive&#x60; or &#x60;unlocked&#x60; reward can&#39;t be added to the basket; a locked &#x60;free&#x60; or &#x60;discount&#x60; reward can, at its regular price. - &#x60;available&#x60;: the milestone is reached and the reward can be used. - &#x60;claimed&#x60;: an &#x60;exclusive&#x60; reward already bought this period or held in this basket (can&#39;t be added again), or a &#x60;free&#x60; or &#x60;discount&#x60; reward whose discounted purchase is complete this period (can be added again at its regular price).  Without an authenticated basket the player is treated as having no milestones. | [optional] 
**VipStatus** | Pointer to **NullableString** | Deprecated alias of &#x60;milestone_status&#x60;, always the same value. Use &#x60;milestone_status&#x60;. | [optional] 
**Purchasable** | Pointer to **bool** | Whether the player can buy this package. Only returned when it has been worked out: when the request sets &#x60;purchasability&#x3D;true&#x60; together with &#x60;basketIdent&#x60;, or when a Milestones reward blocks the package.  - False for a locked or claimed &#x60;exclusive&#x60; reward and a locked &#x60;unlocked&#x60; reward. - With &#x60;purchasability&#x3D;true&#x60;, also false for any other package whose &#x60;milestone_status&#x60; is &#x60;locked&#x60; or &#x60;claimed&#x60;, and (for an authenticated basket) when the player&#39;s purchase limits rule it out. | [optional] 

## Methods

### NewPackage

`func NewPackage() *Package`

NewPackage instantiates a new Package object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPackageWithDefaults

`func NewPackageWithDefaults() *Package`

NewPackageWithDefaults instantiates a new Package object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Package) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Package) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Package) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *Package) HasId() bool`

HasId returns a boolean if a field has been set.

### GetName

`func (o *Package) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Package) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Package) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Package) HasName() bool`

HasName returns a boolean if a field has been set.

### GetDescription

`func (o *Package) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Package) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Package) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Package) HasDescription() bool`

HasDescription returns a boolean if a field has been set.

### GetImage

`func (o *Package) GetImage() string`

GetImage returns the Image field if non-nil, zero value otherwise.

### GetImageOk

`func (o *Package) GetImageOk() (*string, bool)`

GetImageOk returns a tuple with the Image field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImage

`func (o *Package) SetImage(v string)`

SetImage sets Image field to given value.

### HasImage

`func (o *Package) HasImage() bool`

HasImage returns a boolean if a field has been set.

### GetType

`func (o *Package) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Package) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Package) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *Package) HasType() bool`

HasType returns a boolean if a field has been set.

### GetCategory

`func (o *Package) GetCategory() PackageCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *Package) GetCategoryOk() (*PackageCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *Package) SetCategory(v PackageCategory)`

SetCategory sets Category field to given value.

### HasCategory

`func (o *Package) HasCategory() bool`

HasCategory returns a boolean if a field has been set.

### GetBasePrice

`func (o *Package) GetBasePrice() float32`

GetBasePrice returns the BasePrice field if non-nil, zero value otherwise.

### GetBasePriceOk

`func (o *Package) GetBasePriceOk() (*float32, bool)`

GetBasePriceOk returns a tuple with the BasePrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBasePrice

`func (o *Package) SetBasePrice(v float32)`

SetBasePrice sets BasePrice field to given value.

### HasBasePrice

`func (o *Package) HasBasePrice() bool`

HasBasePrice returns a boolean if a field has been set.

### GetSalesTax

`func (o *Package) GetSalesTax() float32`

GetSalesTax returns the SalesTax field if non-nil, zero value otherwise.

### GetSalesTaxOk

`func (o *Package) GetSalesTaxOk() (*float32, bool)`

GetSalesTaxOk returns a tuple with the SalesTax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSalesTax

`func (o *Package) SetSalesTax(v float32)`

SetSalesTax sets SalesTax field to given value.

### HasSalesTax

`func (o *Package) HasSalesTax() bool`

HasSalesTax returns a boolean if a field has been set.

### GetTotalPrice

`func (o *Package) GetTotalPrice() float32`

GetTotalPrice returns the TotalPrice field if non-nil, zero value otherwise.

### GetTotalPriceOk

`func (o *Package) GetTotalPriceOk() (*float32, bool)`

GetTotalPriceOk returns a tuple with the TotalPrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalPrice

`func (o *Package) SetTotalPrice(v float32)`

SetTotalPrice sets TotalPrice field to given value.

### HasTotalPrice

`func (o *Package) HasTotalPrice() bool`

HasTotalPrice returns a boolean if a field has been set.

### GetCurrency

`func (o *Package) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *Package) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *Package) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *Package) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetProratePrice

`func (o *Package) GetProratePrice() float32`

GetProratePrice returns the ProratePrice field if non-nil, zero value otherwise.

### GetProratePriceOk

`func (o *Package) GetProratePriceOk() (*float32, bool)`

GetProratePriceOk returns a tuple with the ProratePrice field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProratePrice

`func (o *Package) SetProratePrice(v float32)`

SetProratePrice sets ProratePrice field to given value.

### HasProratePrice

`func (o *Package) HasProratePrice() bool`

HasProratePrice returns a boolean if a field has been set.

### GetDiscount

`func (o *Package) GetDiscount() float32`

GetDiscount returns the Discount field if non-nil, zero value otherwise.

### GetDiscountOk

`func (o *Package) GetDiscountOk() (*float32, bool)`

GetDiscountOk returns a tuple with the Discount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscount

`func (o *Package) SetDiscount(v float32)`

SetDiscount sets Discount field to given value.

### HasDiscount

`func (o *Package) HasDiscount() bool`

HasDiscount returns a boolean if a field has been set.

### GetDisableQuantity

`func (o *Package) GetDisableQuantity() bool`

GetDisableQuantity returns the DisableQuantity field if non-nil, zero value otherwise.

### GetDisableQuantityOk

`func (o *Package) GetDisableQuantityOk() (*bool, bool)`

GetDisableQuantityOk returns a tuple with the DisableQuantity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableQuantity

`func (o *Package) SetDisableQuantity(v bool)`

SetDisableQuantity sets DisableQuantity field to given value.

### HasDisableQuantity

`func (o *Package) HasDisableQuantity() bool`

HasDisableQuantity returns a boolean if a field has been set.

### GetDisableGifting

`func (o *Package) GetDisableGifting() bool`

GetDisableGifting returns the DisableGifting field if non-nil, zero value otherwise.

### GetDisableGiftingOk

`func (o *Package) GetDisableGiftingOk() (*bool, bool)`

GetDisableGiftingOk returns a tuple with the DisableGifting field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableGifting

`func (o *Package) SetDisableGifting(v bool)`

SetDisableGifting sets DisableGifting field to given value.

### HasDisableGifting

`func (o *Package) HasDisableGifting() bool`

HasDisableGifting returns a boolean if a field has been set.

### GetExpirationDate

`func (o *Package) GetExpirationDate() time.Time`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *Package) GetExpirationDateOk() (*time.Time, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *Package) SetExpirationDate(v time.Time)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *Package) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.

### GetMedia

`func (o *Package) GetMedia() []PackageMedia`

GetMedia returns the Media field if non-nil, zero value otherwise.

### GetMediaOk

`func (o *Package) GetMediaOk() (*[]PackageMedia, bool)`

GetMediaOk returns a tuple with the Media field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedia

`func (o *Package) SetMedia(v []PackageMedia)`

SetMedia sets Media field to given value.

### HasMedia

`func (o *Package) HasMedia() bool`

HasMedia returns a boolean if a field has been set.

### GetOrder

`func (o *Package) GetOrder() int32`

GetOrder returns the Order field if non-nil, zero value otherwise.

### GetOrderOk

`func (o *Package) GetOrderOk() (*int32, bool)`

GetOrderOk returns a tuple with the Order field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrder

`func (o *Package) SetOrder(v int32)`

SetOrder sets Order field to given value.

### HasOrder

`func (o *Package) HasOrder() bool`

HasOrder returns a boolean if a field has been set.

### GetSlug

`func (o *Package) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *Package) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *Package) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *Package) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetUserLimit

`func (o *Package) GetUserLimit() int32`

GetUserLimit returns the UserLimit field if non-nil, zero value otherwise.

### GetUserLimitOk

`func (o *Package) GetUserLimitOk() (*int32, bool)`

GetUserLimitOk returns a tuple with the UserLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserLimit

`func (o *Package) SetUserLimit(v int32)`

SetUserLimit sets UserLimit field to given value.

### HasUserLimit

`func (o *Package) HasUserLimit() bool`

HasUserLimit returns a boolean if a field has been set.

### GetCreatorMetaData

`func (o *Package) GetCreatorMetaData() map[string]interface{}`

GetCreatorMetaData returns the CreatorMetaData field if non-nil, zero value otherwise.

### GetCreatorMetaDataOk

`func (o *Package) GetCreatorMetaDataOk() (*map[string]interface{}, bool)`

GetCreatorMetaDataOk returns a tuple with the CreatorMetaData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatorMetaData

`func (o *Package) SetCreatorMetaData(v map[string]interface{})`

SetCreatorMetaData sets CreatorMetaData field to given value.

### HasCreatorMetaData

`func (o *Package) HasCreatorMetaData() bool`

HasCreatorMetaData returns a boolean if a field has been set.

### GetOptions

`func (o *Package) GetOptions() []string`

GetOptions returns the Options field if non-nil, zero value otherwise.

### GetOptionsOk

`func (o *Package) GetOptionsOk() (*[]string, bool)`

GetOptionsOk returns a tuple with the Options field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptions

`func (o *Package) SetOptions(v []string)`

SetOptions sets Options field to given value.

### HasOptions

`func (o *Package) HasOptions() bool`

HasOptions returns a boolean if a field has been set.

### GetVariables

`func (o *Package) GetVariables() []string`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *Package) GetVariablesOk() (*[]string, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *Package) SetVariables(v []string)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *Package) HasVariables() bool`

HasVariables returns a boolean if a field has been set.

### GetCreatedAt

`func (o *Package) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *Package) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *Package) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *Package) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.

### GetUpdatedAt

`func (o *Package) GetUpdatedAt() time.Time`

GetUpdatedAt returns the UpdatedAt field if non-nil, zero value otherwise.

### GetUpdatedAtOk

`func (o *Package) GetUpdatedAtOk() (*time.Time, bool)`

GetUpdatedAtOk returns a tuple with the UpdatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedAt

`func (o *Package) SetUpdatedAt(v time.Time)`

SetUpdatedAt sets UpdatedAt field to given value.

### HasUpdatedAt

`func (o *Package) HasUpdatedAt() bool`

HasUpdatedAt returns a boolean if a field has been set.

### GetIdent

`func (o *Package) GetIdent() string`

GetIdent returns the Ident field if non-nil, zero value otherwise.

### GetIdentOk

`func (o *Package) GetIdentOk() (*string, bool)`

GetIdentOk returns a tuple with the Ident field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdent

`func (o *Package) SetIdent(v string)`

SetIdent sets Ident field to given value.

### HasIdent

`func (o *Package) HasIdent() bool`

HasIdent returns a boolean if a field has been set.

### GetMilestoneStatus

`func (o *Package) GetMilestoneStatus() string`

GetMilestoneStatus returns the MilestoneStatus field if non-nil, zero value otherwise.

### GetMilestoneStatusOk

`func (o *Package) GetMilestoneStatusOk() (*string, bool)`

GetMilestoneStatusOk returns a tuple with the MilestoneStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMilestoneStatus

`func (o *Package) SetMilestoneStatus(v string)`

SetMilestoneStatus sets MilestoneStatus field to given value.

### HasMilestoneStatus

`func (o *Package) HasMilestoneStatus() bool`

HasMilestoneStatus returns a boolean if a field has been set.

### SetMilestoneStatusNil

`func (o *Package) SetMilestoneStatusNil(b bool)`

 SetMilestoneStatusNil sets the value for MilestoneStatus to be an explicit nil

### UnsetMilestoneStatus
`func (o *Package) UnsetMilestoneStatus()`

UnsetMilestoneStatus ensures that no value is present for MilestoneStatus, not even an explicit nil
### GetVipStatus

`func (o *Package) GetVipStatus() string`

GetVipStatus returns the VipStatus field if non-nil, zero value otherwise.

### GetVipStatusOk

`func (o *Package) GetVipStatusOk() (*string, bool)`

GetVipStatusOk returns a tuple with the VipStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVipStatus

`func (o *Package) SetVipStatus(v string)`

SetVipStatus sets VipStatus field to given value.

### HasVipStatus

`func (o *Package) HasVipStatus() bool`

HasVipStatus returns a boolean if a field has been set.

### SetVipStatusNil

`func (o *Package) SetVipStatusNil(b bool)`

 SetVipStatusNil sets the value for VipStatus to be an explicit nil

### UnsetVipStatus
`func (o *Package) UnsetVipStatus()`

UnsetVipStatus ensures that no value is present for VipStatus, not even an explicit nil
### GetPurchasable

`func (o *Package) GetPurchasable() bool`

GetPurchasable returns the Purchasable field if non-nil, zero value otherwise.

### GetPurchasableOk

`func (o *Package) GetPurchasableOk() (*bool, bool)`

GetPurchasableOk returns a tuple with the Purchasable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPurchasable

`func (o *Package) SetPurchasable(v bool)`

SetPurchasable sets Purchasable field to given value.

### HasPurchasable

`func (o *Package) HasPurchasable() bool`

HasPurchasable returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


