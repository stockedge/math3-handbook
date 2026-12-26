---
title: 概要
---

- $S$ の自由群は、準同型写像 $F(S) \to G$ とマップ $S \to U(G)$ の間の全単射によって特徴付けられます。これは、$S$ および $G$ (@prop:adj-free-group) では自然です。自由アーベル群、自由加群、多項式環は同じ形式 (@ex:adj-free-three) を持ちます。
- 付属語 $F \dashv G$ は全単射 $\mathcal{D}(F(X), Y) \cong \mathcal{C}(X, G(Y))$ であり、$X$ および $Y$ (@def:adj-adjunction) では自然です。 $F$ は左随伴であり、$G$ は右随伴です。
- 単位 $\eta \colon 1 \Rightarrow G F$ と単位 $\varepsilon \colon F G \Rightarrow 1$ は三角形の恒等式を満たし、そのようなペアは付加 (@thm:adj-unit-counit) を決定します。左随伴は、各オブジェクトが $G$ (@thm:adj-universal-arrows) へのユニバーサル矢印を持つ場合に正確に存在します。
- アーベル化、群環、離散空間と非離散空間、余積と積、指数関数と部分集合の直接像と逆像は随伴です (@prop:adj-abelianization、@prop:adj-discrete-indiscrete、@prop:adj-exponential)。
- 反射サブカテゴリは、左随伴 (@def:adj-reflective) を含む完全なサブカテゴリです。右随伴は、カウンユニットが同型 (@thm:adj-reflective) である場合に完全に忠実です。アーベル群、ねじれなし群、ハウスドルフ空間、コンパクト ハウスドルフ空間は反射型 (@prop:adj-hausdorff、@prop:adj-stone-cech) ですが、可換環では場は反射型ではありません。
- 随伴物は固有の自然同型 (@thm:adj-unique) まで固有であり、随伴物は構成されます (@prop:adj-compose)。右アジョイントは限界を保持し、左アジョイントはコリミットを保持します (@thm:adj-preserves-limits)。したがって、忘却関手 $\mathsf{Grp} \to \mathsf{Set}$ には右随伴項がなく、自由群関手には左随伴項がありません。
- ガロア接続は、ポーズセット (@def:adj-galois) 間の付加です。その閉包演算子 $g \circ f$ には、反対側の閉じた要素 (@prop:adj-galois-closure) に対応する閉じた要素があります。完全な格子間では、モノトーン マップはすべての最大下限 (@prop:adj-galois-meets) を正確に保持する場合に下位随伴を持ちます。フロア関数、サブセットのイメージ、および Kuratowski 閉包が例です。
- すべての同値は随伴同値 (@thm:adj-adjoint-equivalence) の一部であり、すべての随伴は、ユニットとカユニットが同型であるオブジェクト間の同型 (@prop:adj-fixed) に制限されます。スカラーの拡張は、スカラーの制限に付随して残されます。
- パッケージ `galois` は、有限ポセット (@alg:adj-galois) とガロア結合の閉じた要素の間の単調マップの下位随伴および上位随伴を計算します。また、有限カテゴリ間の付加の三角形の同一性 (@alg:adj-triangles) もチェックします。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $F \dashv G$ | $F$ は $G$ に隣接したままになります。 |
| $\eta$ |付属語の単位、恒等から $G F$ への自然な変換 | |
| $\varepsilon$ |付属語の単位、$F G$ から恒等への自然な変換 | |
| $G^{\mathrm{ab}}$ |群 $G$ のアーベル化、その交換子部分群による商 | |
| $\mathbb{Z}[G]$ |グループ $G$ のグループ リング | |
| $R^{\times}$ |リングのユニットのグループ $R$ | |
| $\Delta$ |圏からその積までの対角関数とその積 | @sec:adj-gallery |
| $Z^Y$ | $Y$ から $Z$ までのマップのセット | |
| $f_\ast$ |マップ下のサブセットの直接イメージ $f$ | |
| $f^\ast$ |マップ下のサブセットの逆イメージ $f$ | |
| $\forall_f$ |逆イメージの右随伴、ファイバー全体がサブセット内にある点のセット。 @sec:adj-gallery |
| $\beta X$ | Stone-chech による空間のコンパクト化 $X$ | |
| $\lfloor r \rfloor$ |実数 $r$ の下限、最大整数 $r$ | |
