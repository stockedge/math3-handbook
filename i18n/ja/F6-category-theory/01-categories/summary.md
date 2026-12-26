---
title: 概要
---

- 自由群、多項式リング、空間の積、および最小上限の普遍的な性質は 1 つの形状、つまり所定の矢印と、存在し一意であるもう 1 つの矢印 (@sec:cat-opening) を持ちます。
- カテゴリには、オブジェクト、射の射の同集合 $\mathcal{C}(X, Y)$、結合合成、恒等体 $1_X$ (@def:cat-category) があります。複合材料間の方程式は可換図 (@def:cat-commutative-diagram) として描画されます。オブジェクトの ID は一意です (@prop:cat-identity-unique)。
- セット、グループ、アーベル群、リング、ベクトル空間、モジュール、空間、ポセット、およびモノイドとそのマップは、カテゴリ $\mathsf{Set}$、$\mathsf{Grp}$、$\mathsf{Ab}$、$\mathsf{Ring}$、$\mathsf{Vect}_K$、$\mathsf{Mod}_R$、$\mathsf{Top}$、$\mathsf{Pos}$、および $\mathsf{Mon}$ を形成します。射にはソースとターゲットが含まれます。
- モノイドは 1 つのオブジェクトを持つ圏 $\mathsf{B}M$ であり、プレオーダーは 2 つのオブジェクト間で最大 1 つの射を持つ圏 (@prop:cat-thin) です。 $12$ の約数は、$6$ オブジェクトと $18$ 射を与えます。 $K$ 上の行列は、数値 $n$ をオブジェクトとして持つ $\mathrm{Mat}_K$ を形成します。カテゴリ $\mathsf{1}$、$\mathsf{2}$、$\mathsf{3}$ および並列ペアには、$1$、$3$、$6$、および $4$ 射があります。
- 同型射は逆射を伴う射であり、逆射は一意です (@def:cat-isomorphism、@prop:cat-inverse-unique)。 $\mathsf{Top}$ および $\mathsf{Pos}$ では、全単射射は 1 つである必要はありません。半順序では、唯一の同型写像は恒等式 (@prop:cat-poset-iso) です。グループイドは、すべての射が同型である圏です。
- 左側では単型性がキャンセルされ、右側ではエピモーフィズムがキャンセルされます (@def:cat-mono-epi)。構造を持つ集合の範疇では、単射射は単射射 (@thm:cat-mono-concrete) です。 $\mathsf{Set}$ と $\mathsf{Grp}$ の写像は全射写像 (@thm:cat-epi-grp) ですが、$\mathsf{Ring}$ では $\mathbb{Z} \to \mathbb{Q}$ はモノとエピであり同型写像 (@thm:cat-epi-ring) ではなく、密な画像を持つ写像は $\mathsf{Haus}$ ではエピになります。
- 分割単型にはリトラクションがあり、分割エピモルフィズムにはセクション (@def:cat-split) があります。 $\mathsf{Set}$ では、選択した公理が成立するときにすべての全射が正確に分割されます (@prop:cat-split-choice)。分割エピ同型である単型は同型 (@thm:cat-split-iso) です。
- 反対のカテゴリ $\mathcal{C}^{\mathrm{op}}$ は、すべての矢印を反転します。すべてのカテゴリで真であるステートメントには、すべてのカテゴリで真である双対 (@thm:cat-duality) があるため、モノとエピ、リトラクションとセクションは一緒に証明されます。
- 製品カテゴリ $\mathcal{C} \times \mathcal{D}$、$X$ 上のオブジェクトのスライス カテゴリ $\mathcal{C}/X$、および $\mathsf{Grp}$ の $\mathsf{Ab}$ や $\mathsf{Top}$ の $\mathsf{Haus}$ などのサブカテゴリは、古いカテゴリから新しいカテゴリを作成します。射がモノ、エピ、イソのいずれであるかはカテゴリによって異なります。
- $\mathsf{Set}$ のオブジェクトは適切なクラス (@prop:cat-no-set-of-sets) を形成します。小さなカテゴリにはオブジェクトのセットがあり、本のすべてのカテゴリは局所的に小さい (@def:cat-small)。アクセスできない枢機卿からの宇宙、およびLeanの宇宙レベルにより、サイズが正確になります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{ob} \mathcal{C}$ |カテゴリ $\mathcal{C}$ のオブジェクトのクラス | |
| $\mathcal{C}(X, Y)$ |カテゴリ $\mathcal{C}$ の射の集合、$X$ から $Y$ までの射の集合 | |
| $\operatorname{Hom}(X, Y)$ |カテゴリの 2 つのオブジェクトの同集合、$X$ から $Y$ までの射の集合。 |
| $g \circ f$ |圏の 2 つの射の合成。最初は右、次に左です。 @sec:cat-definition |
| $1_X$ |オブジェクト $X$ の恒等射|
| $\mathsf{Set}$ |集合と関数のカテゴリ | @sec:cat-definition |
| $\mathsf{Grp}$ |群と群準同型の圏 | @sec:cat-definition |
| $\mathsf{Ab}$ |アーベル群と群準同型の範疇 | @sec:cat-definition |
| $\mathsf{Ring}$ |環と環準同型の圏 | @sec:cat-definition |
| $\mathsf{CRing}$ |可換環と環準同型の圏 | @sec:cat-definition |
| $\mathsf{Vect}_K$ |フィールド $K$ 上のベクトル空間のカテゴリと線形マップ | |
| $\mathsf{Mod}_R$ |リング $R$ 上のモジュールのカテゴリとモジュール準同型 | |
| $\mathsf{Top}$ |位相空間と連続写像の圏 | @sec:cat-definition |
| $\mathsf{Pos}$ |部分的に順序付けされたセットとモノトーン マップのカテゴリ | @sec:cat-definition |
| $\mathsf{Mon}$ |モノイドとモノイド準同型の圏 | @sec:cat-definition |
| $\mathsf{B}M$ |モノイド $M$ の 1 つのオブジェクトを持つカテゴリ | |
| $\mathrm{Mat}_K$ |フィールド上の行列のカテゴリ|
| $\mathsf{1}$ | 1 つのオブジェクトと 1 つの射を持つ圏 | @sec:cat-small |
| $\mathsf{2}$ |恒等の他に 2 つのオブジェクト 0 と 1 と 0 から 1 までの射を 1 つ持つ圏 | @sec:cat-small |
| $\mathsf{3}$ | 6 つの射を持つ $0 < 1 < 2$ オーダーのカテゴリ | |
| $X \cong Y$ |カテゴリの 2 つのオブジェクトは同型です | @sec:cat-isomorphisms |
| $\mathsf{Haus}$ |ハウスドルフ空間と連続写像のカテゴリ | @sec:cat-mono-epi |
| $\mathcal{C}^{\mathrm{op}}$ |カテゴリ $\mathcal{C}$ の反対のカテゴリ | |
| $\mathcal{C}/X$ |オブジェクト $X$ 上のカテゴリ $\mathcal{C}$ のスライス カテゴリ | |
| $\mathsf{FinSet}$ |有限集合と有限関数の範疇 | @sec:cat-constructions |
