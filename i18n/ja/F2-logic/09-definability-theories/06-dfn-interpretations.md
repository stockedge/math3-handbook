---
title: 解釈
---

F1 は、自然数のペアから整数を構築し、整数のペアから有理数を構築しました。各ステップでは、より小さなシステムの操作のみを使用して、より大きなシステムを定義しました。このセクションでは、そのような構造を一連の式として読み取り、その式がより大きなシステムに関する文をより小さなシステムに戻すことを示します。

## 定義

構造体 $\mathfrak{A}$ および $d \geq 1$ の場合、変数のタプル $(x_1, \dots, x_d)$ には $\bar{x}$ を書き、要素のタプル $A$ には $\bar{a}$ を書きます。定義を短くするために、構築する構造の言語 $\mathcal{L}'$ には関係記号のみを含めます。アリティ $k$ の関数シンボル $f$ は、そのグラフ、アリティ $k + 1$ のリレーション $f(y_1, \dots, y_k) = y$ を通じて処理されます。

::: definition def:dfn-interpretation (解釈)
$\mathfrak{A}$ を $\mathcal{L}$ 構造とし、$\mathfrak{B}$ を $\mathcal{L}'$ 構造とします。 $\mathfrak{A}$ の $\mathfrak{B}$ の**解釈**は、数値 $d \geq 1$ とパラメーターのない $\mathcal{L}$ の式で構成されます。

1. 式 $\delta(\bar{x})$。セット $D \subseteq A^d$、*ドメイン* を定義します。
2. 式 $\varepsilon(\bar{x}, \bar{y})$。これは、$D$ 上の等価関係 $E$ を定義します。
3. アリティ $k$ の $\mathcal{L}'$ の各関係記号 $R$、式 $\varphi_R(\bar{x}_1, \dots, \bar{x}_k)$ について、$D$ の真実は $E$ のクラスにのみ依存します。

$D / E$ から $B$ への全単射 $h$ を組み合わせて、すべての $\bar{a}_i \in D$ に対して $\mathfrak{B} \models R[h[\bar{a}_1], \dots, h[\bar{a}_k]]$ の場合に限り、$\mathfrak{A} \models \varphi_R[\bar{a}_1, \dots, \bar{a}_k]$ になります。ここで、$[\bar{a}]$ は $\bar{a}$ のクラスです。したがって、$\mathfrak{B}$ は $\mathfrak{A}$ で *解釈可能* になります。
:::

数式は、$\mathfrak{A}$ 内に $\mathfrak{B}$ のコピーを構築します。ユニバースは商 $D / E$ であり、関係は $\varphi_R$ によって定義されたものです。マップ $h$ は、このコピーが $\mathfrak{B}$ と同形であることを示しています。

::: example ex:dfn-z-in-n (自然数の中の整数)
$\mathfrak{A} = (\mathbb{N}, +, \cdot)$ と $\mathfrak{B} = (\mathbb{Z}, +, \cdot, <)$ とします。 $d = 2$ を例にとると、@def:int-pair のように、$(a, b)$ のペアは $a - b$ を表します。 $\delta(x_1, x_2)$ を $x_1 = x_1$ として、$D = \mathbb{N}^2$ とし、
$$
\varepsilon(x_1, x_2, y_1, y_2) = (x_1 + y_2 = x_2 + y_1) 。
$$
加算のグラフは $x_1 + y_1 + z_2 = x_2 + y_2 + z_1$ で定義されており、$(x_1 - x_2) + (y_1 - y_2) = z_1 - z_2$ となります。乗算のグラフは次のように定義されます。
$$
x_1 y_1 + x_2 y_2 + z_2 = x_1 y_2 + x_2 y_1 + z_1 ,
$$
$(x_1 - x_2)(y_1 - y_2) = (x_1 y_1 + x_2 y_2) - (x_1 y_2 + x_2 y_1)$から。順序は $\exists w \, (\neg (w = w + w) \wedge x_1 + y_2 + w = x_2 + y_1)$ によって定義され、$x_1 - x_2 < y_1 - y_2$ となります。マップ $h[(a, b)] = a - b$ は $D / E$ から $\mathbb{Z}$ への全単射であり、F1 が残りをチェックしました。 @fig:dfn-interpretation はクラスを示します。
:::

::: figure fig:dfn-interpretation {fig=f2-dfn-interpretation width=0.9}
$(\mathbb{N}, +, \cdot)$ で解釈される整数。定義域は自然数のペア $(a, b)$ の集合であり、式 $\varepsilon$ (ここでは $x_1 + y_2 = x_2 + y_1$) は対角に沿ってペアをグループ化します。各対角線は 1 つのクラスであり、マップ $h$ はそれを末尾に書かれた番号 $a - b$ に送信します。
:::

::: example ex:dfn-q-in-z (整数の有理数)
$\mathfrak{A} = (\mathbb{Z}, +, \cdot)$ と $\mathfrak{B} = (\mathbb{Q}, +, \cdot)$ とします。 $d = 2$、ドメイン $\neg (x_2 = 0)$ ($0$ は $x + x = x$ によって定義されます)、および同等の $x_1 y_2 = x_2 y_1$ (@def:rat-pair と同様) を考えます。加算のグラフは $(x_1 y_2 + x_2 y_1) z_2 = x_2 y_2 z_1$ で定義され、乗算のグラフは $x_1 y_1 z_2 = x_2 y_2 z_1$ で定義されます。各式は、分数間の方程式の分母をクリアします。
:::

::: example ex:dfn-c-in-r (実数の中の複素数)
$\mathfrak{A} = (\mathbb{R}, +, \cdot)$ と $\mathfrak{B} = (\mathbb{C}, +, \cdot)$ とします。 $d = 2$、ドメイン $\mathbb{R}^2$、および同等の $x_1 = y_1 \wedge x_2 = y_2$ を考えて、各クラスが 1 つの要素を持つようにします。加算のグラフは $z_1 = x_1 + y_1 \wedge z_2 = x_2 + y_2$ で定義され、乗算のグラフは $z_1 = x_1 + y_1 \wedge z_2 = x_2 + y_2$ で定義されます。
$$
z_1 + x_2 y_2 = x_1 y_1 \ウェッジ z_2 = x_1 y_2 + x_2 y_1 、
$$
$(x_1 + i x_2)(y_1 + i y_2) = (x_1 y_1 - x_2 y_2) + i (x_1 y_2 + x_2 y_1)$から。マップ $h(a, b) = a + i b$ は、$\mathbb{C}$ へのコピーの同型写像です。
:::

## 文章を翻訳する

解釈により、$\mathfrak{B}$ に関する各式が $\mathfrak{A}$ に関する式に変わります。 $\psi(y_1, \dots, y_k)$を関係記号のみを持つ$\mathcal{L}'$の式とする。その*変換* $\psi^*(\bar{x}_1, \dots, \bar{x}_k)$ は、各変数 $y_i$ を $d$ 変数のタプル $\bar{x}_i$ に置き換え、再帰によって定義されます。

- $(y_i = y_j)^*$ は $\varepsilon(\bar{x}_i, \bar{x}_j)$、$R(y_{i_1}, \dots, y_{i_r})^*$ は $\varphi_R(\bar{x}_{i_1}, \dots, \bar{x}_{i_r})$ です。
- $\bot^* = \bot$、そして翻訳は接続詞と互換性があります。
- $(\exists y \, \psi)^*$ は $\exists \bar{x} \, (\delta(\bar{x}) \wedge \psi^*)$、$(\forall y \, \psi)^*$ は $\forall \bar{x} \, (\delta(\bar{x}) \to \psi^*)$ です。ここで、$\exists \bar{x}$ は $\exists x_1 \cdots \exists x_d$ を表します。

::: proposition prop:dfn-interpretation-transfer (通訳は文章を運ぶ)
$\mathfrak{A}$ における $\mathfrak{B}$ の解釈を与えてみましょう。 $\mathcal{L}'$ およびすべての $\bar{a}_1, \dots, \bar{a}_k \in D$ の各式 $\psi(y_1, \dots, y_k)$ について、
$$
\mathfrak{B} \models \psi[h[\bar{a}_1], \dots, h[\bar{a}_k]] \quad \text{if and Only if} \quad \mathfrak{A} \models \psi^*[\bar{a}_1, \dots, \bar{a}_k] 。
$$
特に、$\mathfrak{B} \models \sigma$ は、$\mathfrak{A} \models \sigma^*$ の場合に限り、$\sigma$ または $\mathcal{L}'$ の各文に対してです。
:::

::: proof
$\psi$ の誘導により。 $y_i = y_j$ の場合、$\varepsilon$ が成立し、$h$ が単射である場合、クラス $[\bar{a}_i]$ と $[\bar{a}_j]$ は正確に等しくなります。 $R$ の場合、@def:dfn-interpretation の $\varphi_R$ の条件になります。接続詞は即時です。 $\exists y \, \psi$ の場合: 一部の $b \in B$ が $\psi$ を満たす場合、左辺が成り立ちます。 $h$ がオンなので、一部の $\bar{a} \in D$ では $b = h[\bar{a}]$ となり、帰納的にこれが右側になります。 $\forall$の場合も同様です。
:::

変換 $\sigma \mapsto \sigma^*$ は、有限個の解釈の公式からプログラムによって計算されます。したがって、$\operatorname{Th}(\mathfrak{A})$ を決定するプログラムは、$\operatorname{Th}(\mathfrak{B})$ を決定するプログラムを提供します。つまり、$\sigma$ を変換してから、$\sigma^*$ を決定します。逆に読むと、$\operatorname{Th}(\mathfrak{B})$ が決定不可能な場合は、$\operatorname{Th}(\mathfrak{A})$ も決定不可能です。 F5 を使用するとこれが正確になり、この形式で使用します。

A. Tarski は、$\operatorname{Th}(\mathbb{R}, +, \cdot, 0, 1)$ が [@tarski1951] で決定可能であることを証明しました。 @ex:dfn-c-in-r の場合、$\operatorname{Th}(\mathbb{C}, +, \cdot)$ も同様です。逆に、第 11 章は、$\operatorname{Th}(\mathbb{N}, +, \cdot)$ が決定不可能であることを証明しています。自然数は、$(\mathbb{Z}, +, \cdot)$ と $d = 1$ で解釈できます。ラグランジュの定理により、自然数は 4 つの整数の 2 乗の和であるため、領域 $\exists u \, \exists v \, \exists w \, \exists t \, (x = u u + v v + w w + t t)$ は $\mathbb{N}$ になります。したがって、$\operatorname{Th}(\mathbb{Z}, +, \cdot)$ も決定できません。

::: check chk:dfn-interpretations
1. @ex:dfn-z-in-n で、整数 $-2$ を表すペアはどれですか?
2. $\mathbb{R}$ の $\mathbb{C}$ の解釈に等価性以外の等価性が必要ないのはなぜですか?
3. $(\mathbb{Z}, <)$についての文章$\forall y \, \exists z \, (y < z)$の訳を@ex:dfn-z-in-nの公式で書きなさい。
:::
