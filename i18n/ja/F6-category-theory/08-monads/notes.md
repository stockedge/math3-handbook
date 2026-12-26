---
title: 注意事項
---

## 歴史

Godement は、層に関する著書の中で、「標準構築」という名前でモナドを使用して、層 [@godement1958] の解像度を構築しました。フーバーは 1961 年に、すべての付加がモナドを与えることを示しました。 1965 年に、Eilenberg と Moore [@eilenbergmoore1965] および Kleisli [@kleisli1965] は、すべてのモナドが付加法から来ることを独立して示しました。アイレンバーグとムーアは代数を使用し、クライスリは自由代数を使用しました。 「トリプル」という名前は 1980 年代まではモナドに一般的であり、一部の作者は今でもそれを使用しています。

ベックは 1967 年の論文 [@beck1967] でモナディシティ定理を証明しましたが、この論文は印刷されるまで数十年間流通しました。マネスはウルトラフィルターモナドを発見し、その代数がコンパクトなハウスドルフ空間 [@manes1969] であることを証明しました。したがって、コンパクトなハウスドルフ空間は、$\mathsf{Set}$ 上のモナドの代数ですが、その演算のアリティに制限はありません。 Moggi はモナドを効果のあるプログラムのモデル [@moggi1991] として提案し、Wadler はモナドを関数型プログラミングの手法 [@wadler1995] にしました。 Haskell はその後すぐに `Monad` クラスを採用し、Lean はそこからそれを引き継ぎました。

## どこへ行くのか

第 9 章では、この章の等化器がコカーネルとなる加法圏とアーベル圏について研究します。第 10 章では、モナドがエンド関手の範疇にあるモノイド オブジェクトであり、その積が合成であることを示しており、これは @sec:mnd-examples の類似性を正確に示しています。 $\mathsf{Set}$ 上のモナドの代数は、@prop:mnd-grp-monadic が示すように、多様な普遍代数、群、環、加群も与えます。

パッケージ `monad` は、@alg:mnd-laws によって有限集合上のモナドの法則をチェックし、@alg:mnd-kleisli によってクライスリ射を構成します。 @alg:mnd-algebras による有限集合上のモナドの代数と、@alg:mnd-ultrafilter による有限集合の限外フィルターをリストします。そのテストでは、maybe、power set、および group action モナドをチェックします。彼らは、$2$集合上の$4$モノイド構造をリスト代数、$2$から同型写像として見つけます。また、$4$ セットの部分マップの Kleisli コンポジット、$3$ セットの $3$ ウルトラフィルター、および状態モナドのプログラムもチェックします。

## マスリブ

Mathlib [@mathlib2026] では、モナドは `CategoryTheory.Monad` で、フィールド `η` および `μ` と法則 `assoc`、`left_unit` および `right_unit` を持ち、コモナドは `CategoryTheory.Comonad` です。 @thm:mnd-from-adjunctionは`Adjunction.toMonad`と`Adjunction.toComonad`です。代数は `Monad.Algebra` で、射は `Monad.Algebra.Hom` です。 @thm:mnd-eilenberg-moore の付属品は、`Monad.free` と `Monad.forget` の間の `Monad.adj` です。 Kleisli カテゴリは `CategoryTheory.Kleisli` で、付属品 `Kleisli.Adjunction.adj` が付いています。比較関手は `Monad.comparison` で、モナディック関手はクラス `MonadicRightAdjoint` です。 @thm:mnd-beckは`Monad.monadicOfCreatesGSplitCoequalizers`、その逆は`Monad.createsGSplitCoequalizersOfMonadic`です。スプリット・コイコライザーは`CategoryTheory.IsSplitCoequalizer`です。

## その他の書籍

[@maclane1998, Chapter VI] は、モナド、代数、比較関手、ベックの定理を扱い、コンパクトなハウスドルフ空間が集合に対してモナドであることを証明します。 [@riehl2016, Chapter 5] は、@thm:mnd-beck と同じ手順で、多くの例とモナディシティ定理の証明を示します。
