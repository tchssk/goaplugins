package testdata

var SimpleCode = `
// Service is the service service interface.
type Service interface {
	// Method implements method.
	Method(context.Context, *Payload) (res *Result, err error)
}

// APIName is the name of the API as defined in the design.
const APIName = "test api"

// APIVersion is the version of the API as defined in the design.
const APIVersion = "0.0.1"

// ServiceName is the name of the service as defined in the design. This is the
// same value that is set in the endpoint request contexts under the ServiceKey
// key.
const ServiceName = "service"

// MethodNames lists the service method names as defined in the design. These
// are the same values that are set in the endpoint request contexts under the
// MethodKey key.
var MethodNames = [1]string{"method"}

type Child struct {
	AttributeBoolean            *bool
	AttributeGrandChild         *GrandChild
	RequiredAttributeGrandChild *GrandChild
}

type GrandChild struct {
	AttributeBoolean *bool
}

// Payload is the payload type of the service service method method.
type Payload struct {
	AttributeBoolean         *bool
	AttributeInt             *int
	AttributeInt32           *int32
	AttributeInt64           *int64
	AttributeUint            *uint
	AttributeUint32          *uint32
	AttributeUint64          *uint64
	AttributeFloat32         *float32
	AttributeFloat64         *float64
	AttributeString          *string
	AttributeBytes           []byte
	AttributeAny             any
	AttributeArray           []string
	AttributeMap             map[string]string
	AttributeChild           *Child
	RequiredAttributeBoolean bool
	RequiredAttributeInt     int
	RequiredAttributeInt32   int32
	RequiredAttributeInt64   int64
	RequiredAttributeUint    uint
	RequiredAttributeUint32  uint32
	RequiredAttributeUint64  uint64
	RequiredAttributeFloat32 float32
	RequiredAttributeFloat64 float64
	RequiredAttributeString  string
	RequiredAttributeBytes   []byte
	RequiredAttributeAny     any
	RequiredAttributeArray   []string
	RequiredAttributeMap     map[string]string
	RequiredAttributeChild   *Child
	Ignored                  *string
}

// Result is the result type of the service service method method.
type Result struct {
	AttributeBoolean         *bool
	AttributeInt             *int
	AttributeInt32           *int32
	AttributeInt64           *int64
	AttributeUint            *uint
	AttributeUint32          *uint32
	AttributeUint64          *uint64
	AttributeFloat32         *float32
	AttributeFloat64         *float64
	AttributeString          *string
	AttributeBytes           []byte
	AttributeAny             any
	AttributeArray           []string
	AttributeMap             map[string]string
	AttributeChild           *Child
	RequiredAttributeBoolean bool
	RequiredAttributeInt     int
	RequiredAttributeInt32   int32
	RequiredAttributeInt64   int64
	RequiredAttributeUint    uint
	RequiredAttributeUint32  uint32
	RequiredAttributeUint64  uint64
	RequiredAttributeFloat32 float32
	RequiredAttributeFloat64 float64
	RequiredAttributeString  string
	RequiredAttributeBytes   []byte
	RequiredAttributeAny     any
	RequiredAttributeArray   []string
	RequiredAttributeMap     map[string]string
	RequiredAttributeChild   *Child
	Ignored                  *string
}

// NewResult initializes result type Result from viewed result type Result.
func NewResult(vres *serviceviews.Result) *Result {
	return newResult(vres.Projected)
}

// NewViewedResult initializes viewed result type Result from result type
// Result using the given view.
func NewViewedResult(res *Result, view string) *serviceviews.Result {
	p := newResultView(res)
	return &serviceviews.Result{Projected: p, View: "default"}
}

// newResult converts projected type Result to service type Result.
func newResult(vres *serviceviews.ResultView) *Result {
	res := &Result{
		AttributeBoolean:       vres.AttributeBoolean,
		AttributeInt:           vres.AttributeInt,
		AttributeInt32:         vres.AttributeInt32,
		AttributeInt64:         vres.AttributeInt64,
		AttributeUint:          vres.AttributeUint,
		AttributeUint32:        vres.AttributeUint32,
		AttributeUint64:        vres.AttributeUint64,
		AttributeFloat32:       vres.AttributeFloat32,
		AttributeFloat64:       vres.AttributeFloat64,
		AttributeString:        vres.AttributeString,
		AttributeBytes:         vres.AttributeBytes,
		AttributeAny:           vres.AttributeAny,
		RequiredAttributeBytes: vres.RequiredAttributeBytes,
		RequiredAttributeAny:   vres.RequiredAttributeAny,
		Ignored:                vres.Ignored,
	}
	if vres.RequiredAttributeBoolean != nil {
		res.RequiredAttributeBoolean = *vres.RequiredAttributeBoolean
	}
	if vres.RequiredAttributeInt != nil {
		res.RequiredAttributeInt = *vres.RequiredAttributeInt
	}
	if vres.RequiredAttributeInt32 != nil {
		res.RequiredAttributeInt32 = *vres.RequiredAttributeInt32
	}
	if vres.RequiredAttributeInt64 != nil {
		res.RequiredAttributeInt64 = *vres.RequiredAttributeInt64
	}
	if vres.RequiredAttributeUint != nil {
		res.RequiredAttributeUint = *vres.RequiredAttributeUint
	}
	if vres.RequiredAttributeUint32 != nil {
		res.RequiredAttributeUint32 = *vres.RequiredAttributeUint32
	}
	if vres.RequiredAttributeUint64 != nil {
		res.RequiredAttributeUint64 = *vres.RequiredAttributeUint64
	}
	if vres.RequiredAttributeFloat32 != nil {
		res.RequiredAttributeFloat32 = *vres.RequiredAttributeFloat32
	}
	if vres.RequiredAttributeFloat64 != nil {
		res.RequiredAttributeFloat64 = *vres.RequiredAttributeFloat64
	}
	if vres.RequiredAttributeString != nil {
		res.RequiredAttributeString = *vres.RequiredAttributeString
	}
	if vres.AttributeArray != nil {
		res.AttributeArray = make([]string, len(vres.AttributeArray))
		for i, val := range vres.AttributeArray {
			res.AttributeArray[i] = val
		}
	}
	if vres.AttributeMap != nil {
		res.AttributeMap = make(map[string]string, len(vres.AttributeMap))
		for key, val := range vres.AttributeMap {
			tk := key
			tv := val
			res.AttributeMap[tk] = tv
		}
	}
	if vres.AttributeChild != nil {
		res.AttributeChild = transformServiceviewsChildViewToChild(vres.AttributeChild)
	}
	if vres.RequiredAttributeArray != nil {
		res.RequiredAttributeArray = make([]string, len(vres.RequiredAttributeArray))
		for i, val := range vres.RequiredAttributeArray {
			res.RequiredAttributeArray[i] = val
		}
	}
	if vres.RequiredAttributeMap != nil {
		res.RequiredAttributeMap = make(map[string]string, len(vres.RequiredAttributeMap))
		for key, val := range vres.RequiredAttributeMap {
			tk := key
			tv := val
			res.RequiredAttributeMap[tk] = tv
		}
	}
	if vres.RequiredAttributeChild != nil {
		res.RequiredAttributeChild = transformServiceviewsChildViewToChild(vres.RequiredAttributeChild)
	}
	return res
}

// newResultView projects result type Result to projected type ResultView using
// the "default" view.
func newResultView(res *Result) *serviceviews.ResultView {
	vres := &serviceviews.ResultView{
		AttributeBoolean:         res.AttributeBoolean,
		AttributeInt:             res.AttributeInt,
		AttributeInt32:           res.AttributeInt32,
		AttributeInt64:           res.AttributeInt64,
		AttributeUint:            res.AttributeUint,
		AttributeUint32:          res.AttributeUint32,
		AttributeUint64:          res.AttributeUint64,
		AttributeFloat32:         res.AttributeFloat32,
		AttributeFloat64:         res.AttributeFloat64,
		AttributeString:          res.AttributeString,
		AttributeBytes:           res.AttributeBytes,
		AttributeAny:             res.AttributeAny,
		RequiredAttributeBoolean: &res.RequiredAttributeBoolean,
		RequiredAttributeInt:     &res.RequiredAttributeInt,
		RequiredAttributeInt32:   &res.RequiredAttributeInt32,
		RequiredAttributeInt64:   &res.RequiredAttributeInt64,
		RequiredAttributeUint:    &res.RequiredAttributeUint,
		RequiredAttributeUint32:  &res.RequiredAttributeUint32,
		RequiredAttributeUint64:  &res.RequiredAttributeUint64,
		RequiredAttributeFloat32: &res.RequiredAttributeFloat32,
		RequiredAttributeFloat64: &res.RequiredAttributeFloat64,
		RequiredAttributeString:  &res.RequiredAttributeString,
		RequiredAttributeBytes:   res.RequiredAttributeBytes,
		RequiredAttributeAny:     res.RequiredAttributeAny,
		Ignored:                  res.Ignored,
	}
	if res.AttributeArray != nil {
		vres.AttributeArray = make([]string, len(res.AttributeArray))
		for i, val := range res.AttributeArray {
			vres.AttributeArray[i] = val
		}
	}
	if res.AttributeMap != nil {
		vres.AttributeMap = make(map[string]string, len(res.AttributeMap))
		for key, val := range res.AttributeMap {
			tk := key
			tv := val
			vres.AttributeMap[tk] = tv
		}
	}
	if res.AttributeChild != nil {
		vres.AttributeChild = transformChildToServiceviewsChildView(res.AttributeChild)
	}
	if res.RequiredAttributeArray != nil {
		vres.RequiredAttributeArray = make([]string, len(res.RequiredAttributeArray))
		for i, val := range res.RequiredAttributeArray {
			vres.RequiredAttributeArray[i] = val
		}
	} else {
		vres.RequiredAttributeArray = []string{}
	}
	if res.RequiredAttributeMap != nil {
		vres.RequiredAttributeMap = make(map[string]string, len(res.RequiredAttributeMap))
		for key, val := range res.RequiredAttributeMap {
			tk := key
			tv := val
			vres.RequiredAttributeMap[tk] = tv
		}
	}
	if res.RequiredAttributeChild != nil {
		vres.RequiredAttributeChild = transformChildToServiceviewsChildView(res.RequiredAttributeChild)
	}
	return vres
}

// transformServiceviewsChildViewToChild builds a value of type *Child from a
// value of type *serviceviews.ChildView.
func transformServiceviewsChildViewToChild(v *serviceviews.ChildView) *Child {
	res := &Child{
		AttributeBoolean: v.AttributeBoolean,
	}
	if v.AttributeGrandChild != nil {
		res.AttributeGrandChild = transformServiceviewsGrandChildViewToGrandChild(v.AttributeGrandChild)
	}
	if v.RequiredAttributeGrandChild != nil {
		res.RequiredAttributeGrandChild = transformServiceviewsGrandChildViewToGrandChild(v.RequiredAttributeGrandChild)
	}

	return res
}

// transformServiceviewsGrandChildViewToGrandChild builds a value of type
// *GrandChild from a value of type *serviceviews.GrandChildView.
func transformServiceviewsGrandChildViewToGrandChild(v *serviceviews.GrandChildView) *GrandChild {
	res := &GrandChild{
		AttributeBoolean: v.AttributeBoolean,
	}

	return res
}

// transformChildToServiceviewsChildView builds a value of type
// *serviceviews.ChildView from a value of type *Child.
func transformChildToServiceviewsChildView(v *Child) *serviceviews.ChildView {
	res := &serviceviews.ChildView{
		AttributeBoolean: v.AttributeBoolean,
	}
	if v.AttributeGrandChild != nil {
		res.AttributeGrandChild = transformGrandChildToServiceviewsGrandChildView(v.AttributeGrandChild)
	}
	if v.RequiredAttributeGrandChild != nil {
		res.RequiredAttributeGrandChild = transformGrandChildToServiceviewsGrandChildView(v.RequiredAttributeGrandChild)
	}

	return res
}

// transformGrandChildToServiceviewsGrandChildView builds a value of type
// *serviceviews.GrandChildView from a value of type *GrandChild.
func transformGrandChildToServiceviewsGrandChildView(v *GrandChild) *serviceviews.GrandChildView {
	res := &serviceviews.GrandChildView{
		AttributeBoolean: v.AttributeBoolean,
	}

	return res
}

func (p *Payload) SetAttributeBoolean(v *bool) {
	p.AttributeBoolean = v
}

func (p *Payload) SetAttributeInt(v *int) {
	p.AttributeInt = v
}

func (p *Payload) SetAttributeInt32(v *int32) {
	p.AttributeInt32 = v
}

func (p *Payload) SetAttributeInt64(v *int64) {
	p.AttributeInt64 = v
}

func (p *Payload) SetAttributeUint(v *uint) {
	p.AttributeUint = v
}

func (p *Payload) SetAttributeUint32(v *uint32) {
	p.AttributeUint32 = v
}

func (p *Payload) SetAttributeUint64(v *uint64) {
	p.AttributeUint64 = v
}

func (p *Payload) SetAttributeFloat32(v *float32) {
	p.AttributeFloat32 = v
}

func (p *Payload) SetAttributeFloat64(v *float64) {
	p.AttributeFloat64 = v
}

func (p *Payload) SetAttributeString(v *string) {
	p.AttributeString = v
}

func (p *Payload) SetAttributeBytes(v []byte) {
	p.AttributeBytes = v
}

func (p *Payload) SetAttributeAny(v any) {
	p.AttributeAny = v
}

func (p *Payload) SetAttributeArray(v []string) {
	p.AttributeArray = v
}

func (p *Payload) SetAttributeMap(v map[string]string) {
	p.AttributeMap = v
}

func (p *Payload) SetAttributeChild(v *Child) {
	p.AttributeChild = v
}

func (p *Payload) SetRequiredAttributeBoolean(v bool) {
	p.RequiredAttributeBoolean = v
}

func (p *Payload) SetRequiredAttributeInt(v int) {
	p.RequiredAttributeInt = v
}

func (p *Payload) SetRequiredAttributeInt32(v int32) {
	p.RequiredAttributeInt32 = v
}

func (p *Payload) SetRequiredAttributeInt64(v int64) {
	p.RequiredAttributeInt64 = v
}

func (p *Payload) SetRequiredAttributeUint(v uint) {
	p.RequiredAttributeUint = v
}

func (p *Payload) SetRequiredAttributeUint32(v uint32) {
	p.RequiredAttributeUint32 = v
}

func (p *Payload) SetRequiredAttributeUint64(v uint64) {
	p.RequiredAttributeUint64 = v
}

func (p *Payload) SetRequiredAttributeFloat32(v float32) {
	p.RequiredAttributeFloat32 = v
}

func (p *Payload) SetRequiredAttributeFloat64(v float64) {
	p.RequiredAttributeFloat64 = v
}

func (p *Payload) SetRequiredAttributeString(v string) {
	p.RequiredAttributeString = v
}

func (p *Payload) SetRequiredAttributeBytes(v []byte) {
	p.RequiredAttributeBytes = v
}

func (p *Payload) SetRequiredAttributeAny(v any) {
	p.RequiredAttributeAny = v
}

func (p *Payload) SetRequiredAttributeArray(v []string) {
	p.RequiredAttributeArray = v
}

func (p *Payload) SetRequiredAttributeMap(v map[string]string) {
	p.RequiredAttributeMap = v
}

func (p *Payload) SetRequiredAttributeChild(v *Child) {
	p.RequiredAttributeChild = v
}

func (p *Result) SetAttributeBoolean(v *bool) {
	p.AttributeBoolean = v
}

func (p *Result) SetAttributeInt(v *int) {
	p.AttributeInt = v
}

func (p *Result) SetAttributeInt32(v *int32) {
	p.AttributeInt32 = v
}

func (p *Result) SetAttributeInt64(v *int64) {
	p.AttributeInt64 = v
}

func (p *Result) SetAttributeUint(v *uint) {
	p.AttributeUint = v
}

func (p *Result) SetAttributeUint32(v *uint32) {
	p.AttributeUint32 = v
}

func (p *Result) SetAttributeUint64(v *uint64) {
	p.AttributeUint64 = v
}

func (p *Result) SetAttributeFloat32(v *float32) {
	p.AttributeFloat32 = v
}

func (p *Result) SetAttributeFloat64(v *float64) {
	p.AttributeFloat64 = v
}

func (p *Result) SetAttributeString(v *string) {
	p.AttributeString = v
}

func (p *Result) SetAttributeBytes(v []byte) {
	p.AttributeBytes = v
}

func (p *Result) SetAttributeAny(v any) {
	p.AttributeAny = v
}

func (p *Result) SetAttributeArray(v []string) {
	p.AttributeArray = v
}

func (p *Result) SetAttributeMap(v map[string]string) {
	p.AttributeMap = v
}

func (p *Result) SetAttributeChild(v *Child) {
	p.AttributeChild = v
}

func (p *Result) SetRequiredAttributeBoolean(v bool) {
	p.RequiredAttributeBoolean = v
}

func (p *Result) SetRequiredAttributeInt(v int) {
	p.RequiredAttributeInt = v
}

func (p *Result) SetRequiredAttributeInt32(v int32) {
	p.RequiredAttributeInt32 = v
}

func (p *Result) SetRequiredAttributeInt64(v int64) {
	p.RequiredAttributeInt64 = v
}

func (p *Result) SetRequiredAttributeUint(v uint) {
	p.RequiredAttributeUint = v
}

func (p *Result) SetRequiredAttributeUint32(v uint32) {
	p.RequiredAttributeUint32 = v
}

func (p *Result) SetRequiredAttributeUint64(v uint64) {
	p.RequiredAttributeUint64 = v
}

func (p *Result) SetRequiredAttributeFloat32(v float32) {
	p.RequiredAttributeFloat32 = v
}

func (p *Result) SetRequiredAttributeFloat64(v float64) {
	p.RequiredAttributeFloat64 = v
}

func (p *Result) SetRequiredAttributeString(v string) {
	p.RequiredAttributeString = v
}

func (p *Result) SetRequiredAttributeBytes(v []byte) {
	p.RequiredAttributeBytes = v
}

func (p *Result) SetRequiredAttributeAny(v any) {
	p.RequiredAttributeAny = v
}

func (p *Result) SetRequiredAttributeArray(v []string) {
	p.RequiredAttributeArray = v
}

func (p *Result) SetRequiredAttributeMap(v map[string]string) {
	p.RequiredAttributeMap = v
}

func (p *Result) SetRequiredAttributeChild(v *Child) {
	p.RequiredAttributeChild = v
}

func (p *Child) SetAttributeBoolean(v *bool) {
	p.AttributeBoolean = v
}

func (p *Child) SetAttributeGrandChild(v *GrandChild) {
	p.AttributeGrandChild = v
}

func (p *Child) SetRequiredAttributeGrandChild(v *GrandChild) {
	p.RequiredAttributeGrandChild = v
}

func (p *GrandChild) SetAttributeBoolean(v *bool) {
	p.AttributeBoolean = v
}
`

var ServiceWithCollectionCode = `
// Service is the service service interface.
type Service interface {
	// Method implements method.
	Method(context.Context) (res ResultCollection, err error)
}

// APIName is the name of the API as defined in the design.
const APIName = "test api"

// APIVersion is the version of the API as defined in the design.
const APIVersion = "0.0.1"

// ServiceName is the name of the service as defined in the design. This is the
// same value that is set in the endpoint request contexts under the ServiceKey
// key.
const ServiceName = "service"

// MethodNames lists the service method names as defined in the design. These
// are the same values that are set in the endpoint request contexts under the
// MethodKey key.
var MethodNames = [1]string{"method"}

type Result struct {
	AttributeBoolean *bool
}

// ResultCollection is the result type of the service service method method.
type ResultCollection []*Result

// NewResultCollection initializes result type ResultCollection from viewed
// result type ResultCollection.
func NewResultCollection(vres serviceviews.ResultCollection) ResultCollection {
	return newResultCollection(vres.Projected)
}

// NewViewedResultCollection initializes viewed result type ResultCollection
// from result type ResultCollection using the given view.
func NewViewedResultCollection(res ResultCollection, view string) serviceviews.ResultCollection {
	p := newResultCollectionView(res)
	return serviceviews.ResultCollection{Projected: p, View: "default"}
}

// newResultCollection converts projected type ResultCollection to service type
// ResultCollection.
func newResultCollection(vres serviceviews.ResultCollectionView) ResultCollection {
	res := make(ResultCollection, len(vres))
	for i, n := range vres {
		res[i] = newResult(n)
	}
	return res
}

// newResultCollectionView projects result type ResultCollection to projected
// type ResultCollectionView using the "default" view.
func newResultCollectionView(res ResultCollection) serviceviews.ResultCollectionView {
	vres := make(serviceviews.ResultCollectionView, len(res))
	for i, n := range res {
		vres[i] = newResultView(n)
	}
	return vres
}

// newResult converts projected type Result to service type Result.
func newResult(vres *serviceviews.ResultView) *Result {
	res := &Result{
		AttributeBoolean: vres.AttributeBoolean,
	}
	return res
}

// newResultView projects result type Result to projected type ResultView using
// the "default" view.
func newResultView(res *Result) *serviceviews.ResultView {
	vres := &serviceviews.ResultView{
		AttributeBoolean: res.AttributeBoolean,
	}
	return vres
}

func (p *Result) SetAttributeBoolean(v *bool) {
	p.AttributeBoolean = v
}
`

var ServiceWithDefaultCode = `
// Service is the service service interface.
type Service interface {
	// Method implements method.
	Method(context.Context, *Payload) (err error)
}

// APIName is the name of the API as defined in the design.
const APIName = "test api"

// APIVersion is the version of the API as defined in the design.
const APIVersion = "0.0.1"

// ServiceName is the name of the service as defined in the design. This is the
// same value that is set in the endpoint request contexts under the ServiceKey
// key.
const ServiceName = "service"

// MethodNames lists the service method names as defined in the design. These
// are the same values that are set in the endpoint request contexts under the
// MethodKey key.
var MethodNames = [1]string{"method"}

// Payload is the payload type of the service service method method.
type Payload struct {
	AttributeDefault string
}

func (p *Payload) SetAttributeDefault(v string) {
	p.AttributeDefault = v
}
`
