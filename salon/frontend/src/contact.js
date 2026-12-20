import { formatINR } from './api/client'
import { buildUpiUri } from './components/UpiQrBox'

export const SUPPORT_CONTACT = {
  brand: 'DnyansonsDesk',
  company: 'Dnyansons',
  contactPerson: 'Dnyansons Team',
  email: 'support@dnyansons.com',
  emailHref: 'mailto:support@dnyansons.com',
  phoneDisplay: '+91 8459504084',
  phoneHref: 'tel:+918459504084',
  whatsappNumber: '918459504084',
  supportHours: 'Mon–Sat · 9:30 AM – 8:00 PM IST',
}

export function buildWhatsAppUrl(message) {
  const text =
    message ||
    'Hello DnyansonsDesk Team, I would like a quick demo and onboarding help for my salon.'
  return `https://wa.me/${SUPPORT_CONTACT.whatsappNumber}?text=${encodeURIComponent(text)}`
}

export function normalizeWhatsAppPhone(phone) {
  let digits = String(phone || '').replace(/\D/g, '')
  if (digits.length === 11 && digits.startsWith('0')) {
    digits = digits.slice(1)
  }
  if (digits.length === 10) {
    return `91${digits}`
  }
  if (digits.length >= 11 && digits.length <= 15) {
    return digits
  }
  return ''
}

export function buildCustomerWhatsAppUrl(phone, message) {
  const target = normalizeWhatsAppPhone(phone)
  if (!target) return ''
  return `https://wa.me/${target}?text=${encodeURIComponent(message || '')}`
}

function formatReadableDate(isoDate) {
  if (!isoDate || !/^\d{4}-\d{2}-\d{2}$/.test(isoDate)) return isoDate || ''
  const [y, m, d] = isoDate.split('-').map(Number)
  return new Date(y, m - 1, d).toLocaleDateString('en-IN', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
}

export function buildAppointmentReminderMessage(appointment, salon) {
  if (!appointment) return ''
  const salonName = salon?.name || 'Our Salon'
  const dateLabel = formatReadableDate(appointment.appointment_date)
  const timeSlot = appointment.end_time
    ? `${appointment.start_time} – ${appointment.end_time}`
    : appointment.start_time || ''
  const servicesList =
    (appointment.services || [])
      .map((s) => s.service_name)
      .filter(Boolean)
      .join(', ') || 'Salon Service'
  const stylist = appointment.staff_name || 'Assigned at salon desk'
  const locationLine = [salon?.address, salon?.city].filter(Boolean).join(', ')

  const lines = [
    `Hello *${appointment.customer_name || 'Guest'}*,`,
    '',
    `This is an appointment reminder from *${salonName}*.`,
    '',
    `Date: ${dateLabel}`,
    `Time: ${timeSlot}`,
    `Services: ${servicesList}`,
    `Stylist: ${stylist}`,
    `Estimated Total: ${formatINR(appointment.estimated_amount)}`,
    locationLine ? `Address: ${locationLine}` : null,
    salon?.phone ? `Salon Phone: ${salon.phone}` : null,
    '',
    'Please reply if you need to reschedule. We look forward to seeing you!',
  ].filter((line) => line !== null)

  return lines.join('\n')
}

export function buildAppointmentReminderUrl(appointment, salon) {
  if (!appointment) return ''
  return buildCustomerWhatsAppUrl(
    appointment.customer_phone,
    buildAppointmentReminderMessage(appointment, salon)
  )
}

export function buildInvoiceReceiptMessage(invoice, salon, overrideDueAmount = null) {
  if (!invoice) return ''
  const salonName = salon?.name || 'Our Salon'
  const totalAmount = Number(invoice.total_amount || 0)
  const paidAmount = Number(invoice.paid_amount || 0)
  const computedDue = Math.max(0, totalAmount - paidAmount)
  const payableAmount =
    overrideDueAmount !== null && overrideDueAmount !== undefined
      ? Math.max(0, Number(overrideDueAmount || 0))
      : computedDue

  const itemLines = (invoice.items || []).map(
    (it) => `• ${it.description} × ${it.qty} = ${formatINR(it.line_total)}`
  )

  const upiUri =
    payableAmount > 0 && salon?.upi_id
      ? buildUpiUri({
          upiId: salon.upi_id,
          salonName,
          amount: payableAmount,
          note: invoice.invoice_number,
        })
      : ''

  const lines = [
    `Hello *${invoice.customer_name || 'Guest'}*,`,
    '',
    `Thank you for visiting *${salonName}*! Here is your bill summary:`,
    '',
    `Invoice: *${invoice.invoice_number}* (${formatReadableDate(invoice.invoice_date)})`,
    ...(itemLines.length > 0 ? ['Services / Items:', ...itemLines] : []),
    '',
    `Subtotal: ${formatINR(invoice.subtotal)}`,
    Number(invoice.discount_amount || 0) > 0
      ? `Discount: -${formatINR(invoice.discount_amount)}`
      : null,
    Number(invoice.tax_amount || 0) > 0
      ? `GST (${invoice.tax_pct}%): ${formatINR(invoice.tax_amount)}`
      : null,
    `*Grand Total: ${formatINR(totalAmount)}*`,
    `Paid: ${formatINR(paidAmount)}${
      invoice.payment_method ? ` (${String(invoice.payment_method).toUpperCase()})` : ''
    }`,
    payableAmount > 0
      ? `*Balance Due: ${formatINR(payableAmount)}*`
      : `Status: PAID${invoice.payment_status === 'paid' ? ' (Thank you!)' : ''}`,
    upiUri ? '' : null,
    upiUri ? `UPI ID: ${salon.upi_id}` : null,
    upiUri ? `Pay via UPI: ${upiUri}` : null,
    !upiUri && payableAmount > 0 && salon?.upi_id
      ? `UPI ID: ${salon.upi_id}`
      : null,
    salon?.phone ? '' : null,
    salon?.phone ? `Questions? Call ${salonName}: ${salon.phone}` : null,
  ].filter((line) => line !== null)

  return lines.join('\n')
}

export function buildInvoiceWhatsAppUrl(invoice, salon, overrideDueAmount = null) {
  if (!invoice) return ''
  return buildCustomerWhatsAppUrl(
    invoice.customer_phone,
    buildInvoiceReceiptMessage(invoice, salon, overrideDueAmount)
  )
}
