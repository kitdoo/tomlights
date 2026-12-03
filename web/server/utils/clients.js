// gRPC service clients (proto files synced into web/proto by `make proto`).
export const catalogClient = () => getServiceClient('catalog.proto', 'tomlights.grpc.catalog.v1.CatalogService')
export const authClient = () => getServiceClient('auth.proto', 'tomlights.grpc.auth.v1.AuthService')
export const productsClient = () => getServiceClient('product.proto', 'tomlights.grpc.product.v1.ProductsService')
export const pricesClient = () => getServiceClient('price.proto', 'tomlights.grpc.price.v1.PricesService')
export const ordersClient = () => getServiceClient('order.proto', 'tomlights.grpc.order.v1.OrdersService')
export const inquiryClient = () => getServiceClient('inquiry.proto', 'tomlights.grpc.inquiry.v1.InquiryService')
export const faqClient = () => getServiceClient('faq.proto', 'tomlights.grpc.faq.v1.FaqService')

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

/** Route param that must be a UUID; 404 otherwise. */
export function uuidParam(event, name) {
  const value = getRouterParam(event, name)
  if (!value || !UUID.test(value)) {
    throw createError({ statusCode: 404, data: { error: { code: 'NOT_FOUND', message: 'not found' } } })
  }
  return value
}

/** Reads a JSON body, always returning an object. */
export async function jsonBody(event) {
  const body = await readBody(event).catch(() => null)
  return body && typeof body === 'object' ? body : {}
}
