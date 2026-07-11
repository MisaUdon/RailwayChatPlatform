export interface CurrentPageContext {
  url: string
  title: string
  text: string
}

const triggerPhrase = '结合当前页面'
const maxPageTextLength = 12000

export const shouldUseCurrentPage = (message: string) => message.includes(triggerPhrase)

export const captureCurrentPageContext = (): CurrentPageContext => {
  const main = document.querySelector('.app-main') ?? document.body
  const text = normalizeVisibleText(main.textContent ?? '')

  return {
    url: window.location.href,
    title: document.title,
    text: text.length > maxPageTextLength ? `${text.slice(0, maxPageTextLength)}……` : text,
  }
}

const normalizeVisibleText = (text: string) =>
  text
    .replace(/\s+/g, ' ')
    .replace(/\n{3,}/g, '\n\n')
    .trim()
