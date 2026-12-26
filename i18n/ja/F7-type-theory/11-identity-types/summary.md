---
title: 概要
---

- 平等には 2 つの形式があります。カーネルによって決定される定義上の平等と、その用語が証明 (@fig:idty-opening) である ID タイプです。Leanでは、`Eq` は `Prop` の ID タイプであり、書き換えは削除です。
- ID タイプには、形成 $\mathrm{refl}$ と、その計算ルール (@def:idty-identity、@def:idty-j、@fig:idty-j) を備えたエリミネーター J があります。Leanの `Eq.rec` は、その基本形では J です。第 9 章のカーネルは、`Id` および J (@alg:idty-j) を受け入れます。
- パス誘導により、対称性、推移性、関数の動作、およびトランスポートが与えられます (@prop:idty-symm、@prop:idty-trans、@prop:idty-ap、@def:idty-transport、@prop:idty-transport、@fig:idty-transport)。タイプのパスはパス (@thm:idty-groupoid、@fig:idty-groupoid) までのグループイドを形成し、カーネルは各法則 (@alg:idty-paths) をチェックします。
- UIP と公理 K は等価であり (@def:idty-uip、@thm:idty-k-uip)、グループイド モデルはどちらもルール (@thm:idty-hofmann-streicher、@fig:idty-groupoid-model) に従わないことを示しています。Leanでは、どちらも証明により無関連性を保持します (@prop:idty-lean-uip)。
- 関数の拡張性もルールに従いません。Leanは商からそれを証明しており、W タイプにはそれが必要です。
- 型はスペースとして読み取られます。短縮可能な型、命題、および集合は最初の h レベル (@def:idty-contractible、@fig:idty-hlevels) です。同値は双反転マップ (@def:idty-equivalence) であり、小さな有限型には $n!$ 個の同値 (@alg:idty-equivs) があります。
- 一価公理は、$\mathrm{idtoeqv}$ を等価 (@def:idty-univalence、@fig:idty-univalence) にし、関数拡張性 (@thm:idty-ua-funext) を意味します。単純なセットと立方体セットのモデルがあります。
- `Bool ≃ Bool` には 2 つの要素 (@prop:idty-bool-equivs、@fig:idty-bool) があるため、一価性はLeanの証明の無関連性 (@thm:idty-not-lean、@fig:idty-lean) と矛盾します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathrm{Id}_A(a, b)$ | $A$ の用語 $a$ および $b$ の ID タイプ | |
| $\mathrm{refl}_a$ | $a$ の反射パス | |
| $\mathrm{J}$ | ID タイプのエリミネーター、パス誘導 | @sec:idty-rules |
| $\mathrm{sym}(p)$ |パスの逆 $p$ | |
| $\mathrm{trans}(p, q)$ |パス $p$ と $q$ の複合 | |
| $\mathrm{ap}_f$ |パスに対する関数 $f$ のアクション | |
| $\mathrm{transport}^P(p, u)$ |ファミリ $P$ のパス $p$ に沿った $u$ の転送 | |
| $\mathrm{isContr}(A)$ | $A$ が収縮可能であるという証明の種類 | |
| $\mathrm{isProp}(A)$ | $A$ が命題である証明の種類 | |
| $\mathrm{isSet}(A)$ | $A$ が集合である証明の種類 | |
| $\mathrm{biinv}(f)$ | $f$ の左と右の逆の型とそのパス | |
| $A \simeq B$ | $A$ から $B$ までの等価性のタイプ | |
| $\mathrm{idtoeqv}$ |型間のパスから等価物へのマップ | @sec:idty-homotopy |
| $\mathrm{ua}$ |一価によって与えられる $\mathrm{idtoeqv}$ の逆数 | |
