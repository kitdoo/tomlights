// Order inquiry form schema, shared by the form (components/landing/
// InquiryForm.vue) and POST /api/inquiry. Limits mirror
// proto/services/grpc/inquiry/v1/inquiry_service.proto. `msg` maps an error
// key to text: the form passes the translation, the server keeps the key.
import { z } from 'zod'

export const INQUIRY_MAX_ITEMS = 50
// Pieces per product (proto: 1–5000; entities.InquiryMaxQuantity).
export const INQUIRY_MAX_QUANTITY = 5000

export function inquirySchema(msg = (key) => key) {
  const text = (max) => z.string().trim().max(max, msg('tooLong'))
  const optional = (max) => text(max).optional().default('')
  return z.object({
    email: text(254).min(1, msg('emailRequired')).pipe(z.email(msg('emailInvalid'))),
    phone: text(40).min(1, msg('phoneRequired')),
    name: text(200).min(1, msg('nameRequired')),
    items: z.array(z.object({
      sku: text(64).min(1, msg('skuRequired')),
      quantity: z.coerce.number(msg('quantityInvalid'))
        .int(msg('quantityInvalid'))
        .min(1, msg('quantityInvalid'))
        .max(INQUIRY_MAX_QUANTITY, msg('quantityInvalid'))
        .default(1),
    })).min(1, msg('itemsRequired')).max(INQUIRY_MAX_ITEMS, msg('itemsTooMany')),
    message: optional(4000),
  })
}
