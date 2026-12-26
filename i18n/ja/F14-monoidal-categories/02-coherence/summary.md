---
title: 概要
---

- 単語とは、文字と $I$ で囲まれた表現です。その単純な単語は、その文字のシーケンス (@def:mlch-word) です。自由モノイダル圏 $\mathcal{F}(S)$ には、オブジェクトとしての単語と、射 (@def:mlch-free) としての $\alpha$、$\lambda$、および $\rho$ の形式的複合体が含まれます。モノイド範疇内のオブジェクト $X_s$ を選択すると、$\mathcal{F}(S)$ (@prop:mlch-free) から厳密なモノイド関数が 1 つだけ与えられます。
- モジュールエンド関手は、同型 $\gamma \colon F(X) \otimes Y \to F(X \otimes Y)$ と 2 つのルール (@def:mlch-module-endofunctor) を持つ関手 $F$ です。それらの 2 つの間の射は、$I$ (@lem:mlch-value) の値によって固定されます。これらは、合成下で厳密なモノイド カテゴリ $\mathcal{E}(\mathcal{C})$ を形成します (@prop:mlch-endofunctors-strict)。
- 厳密なモノイド範疇 $\alpha$、$\lambda$、および $\rho$ は恒等式 (@def:mlch-strict) です。関手 $A \mapsto A \otimes -$ は $\mathcal{C}$ から $\mathcal{E}(\mathcal{C})$ までのモノイド同値であるため、各モノイド カテゴリは厳密なカテゴリ (@thm:mlch-strictification) と等価です。
- 同じ平単語を持つ 2 つの単語の間には形式射が 1 つだけありますが、異なる平単語を持つ単語の間には形式射はありません (@thm:mlch-coherence)。したがって、各形式図は各モノイダル圏 (@cor:mlch-diagrams) 内で可換になります。
- この定理は、2 つの単語が偶然同じ値を持つ図や、他のマップが出現する図 (@ex:mlch-not-formal) については何も述べていません。製品の選択の余地がないため、可算セットのスケルトンは厳密です (@prop:mlch-isbell)。一部のモノイド カテゴリは、厳密で骨格的なカテゴリ (@prop:mlch-skeletal) と同等ではありません。
- 緩いモノイド関手の場合、積の因数 $F(X_1), \dots, F(X_n)$ から $F$ へのすべての方法が一致します (@thm:mlch-iterated)。それぞれの強いモノイダル関手は、両方のカテゴリ (@prop:mlch-strict-functor) を厳密化した後、厳密なものになります。
- $n$ 因子の場合、左側のすべてのブラケットから右側のすべてのブラケットへのルートは、$n - 2$ ステップと $(n - 1)(n - 2)/2$ ステップ (@prop:mlch-routes) の間にあります。括弧は準面体の点です。
- コヒーレンス定理には他に 2 つの証明があります。括弧のグラフの面を五角形と正方形で閉じます。もう 1 つは各単語を通常の形式に戻し、Mathlib はこれを戦術 `monoidal` に使用します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\bar v$ |単語 $v$ の単純な単語、その文字の並び | |
| $r(p)$ |すべての括弧が右側にあるシーケンス $p$ の通常形式 | |
| $\mathcal{F}(S)$ |セット $S$ 上のフリー モノイダル カテゴリ | |
| $\operatorname{ev}_X$ |各文字 $s$ を $X_s$ に送信する $\mathcal{F}(S)$ からの厳密関手 | |
| $v(X)$ |オブジェクト $\operatorname{ev}_X(v)$、オブジェクト $X_s$ の製品です。 |
| $(F, \gamma)$ |モジュールエンド関手とその構造マップ | @sec:mlch-cayley |
| $\mathcal{E}(\mathcal{C})$ | $\mathcal{C}$ のモジュール エンド関手の厳密なモノイド カテゴリ | |
| $\Lambda$ | $\mathcal{C}$ から $\mathcal{E}(\mathcal{C})$ への等価 $A \mapsto A \otimes -$ | |
| $\varphi_v$ |単語 $v$ のモノイド関手の標準マップ | |
| $[\mathbf{X}]$ |すべての括弧が右側にあるオブジェクトのシーケンス $\mathbf{X}$ の積 | |
| $m(w)$ |単語 $w$ の尺度​​。ステップごとに小さくなります。 |
