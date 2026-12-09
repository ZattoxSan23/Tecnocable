import {describe,it,expect} from 'vitest';
import {renderToStaticMarkup} from 'react-dom/server';
import {RatingReviewBatch, pendingRatingReviews, toggleReviewSelection} from './RatingReviewBatch';

describe('RatingReviewBatch',()=>{
 const items=[{id:'a',title:'Same title',age_rating:'UNRATED',age_rating_source:'UNVERIFIED'}, {id:'b',title:'Same title',age_rating:'18+',age_rating_source:'EDITORIAL_VERIFIED'}, {id:'c',title:'Imported',age_rating:'13+',age_rating_source:'UNVERIFIED'}];
 it('selects unresolved entries by ID without changing verified homonyms',()=>{
  expect(pendingRatingReviews(items).map(x=>x.id)).toEqual(['a','c']);
  expect(toggleReviewSelection(['a'],'c')).toEqual(['a','c']);
  expect(toggleReviewSelection(['a','c'],'a')).toEqual(['c']);
 });
 it('reopens confirmed titles with persisted conflicts',()=>{
  expect(pendingRatingReviews([{id:'saved',title:'Reviewed title',age_rating:'18+',age_rating_source:'EDITORIAL_VERIFIED',rating_conflict:{reason:'EVIDENCE_CHANGED'}}])).toHaveLength(1);
 });
 it('offers individual review and leaves publication out of batch actions',()=>{
  const html=renderToStaticMarkup(<RatingReviewBatch items={items} onReview={()=>{}} />);
  expect(html).toContain('Revisar lote');expect(html).toContain('motivo');expect(html).toContain('2 pendientes');
  expect(html).not.toContain('Publicar lote');
 });
});
