/**
 * Which of MC4DB's cards stand for a card MarvelCDB does not have.
 *
 * A pack that prints two copies of a card under two numbers gives MC4DB two
 * records, the second marked `duplicate_of_code`. MarvelCDB keeps one record
 * and counts the copies in `quantity`. Taking MC4DB's second record would put
 * the same card in the list twice: Elektra's Sai was there as 63012 and 63040.
 *
 * Only a repeat of a card from the same pack is left out. A reprint of a card
 * from another pack is a card of this pack, and is kept.
 */

/** True when `card` repeats a card MarvelCDB already lists in the same pack. */
export function isRepeatedPrinting(card, pack, marvelCdbPack) {
  const original = card.duplicate_of_code;
  return typeof original === 'string' && original !== '' && marvelCdbPack.get(original) === pack;
}
