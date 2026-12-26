---
title: Kan 拡張としての随伴語
---

このセクションでは、随伴関手は Kan 拡張であり、左随伴関数は左 Kan 拡張を保持することを示します。

## 随伴物

::: theorem thm:kan-adjoints (随伴語はKan拡張です)
$F \colon \mathcal{C} \to \mathcal{D}$ を $G \colon \mathcal{D} \to \mathcal{C}$ に隣接させて、単位 $\eta \colon 1_{\mathcal{C}} \Rightarrow G F$ と単位 $\varepsilon \colon F G \Rightarrow 1_{\mathcal{D}}$ を付けます。各関手 $A \colon \mathcal{C} \to \mathcal{E}$ について、ペア $(A G, A \eta)$ は、$F$ に沿った $A$ の左 Kan 拡張です。特に、
$$ G \cong \operatorname{Lan}_F 1_{\mathcal{C}} , \qquad F \cong \operatorname{Ran}_G 1_{\mathcal{D}} , $$ {#eq:kan-adjoints}
ユニット $\eta$ とユニット $\varepsilon$ を使用します。
:::

::: proof
$S \colon \mathcal{D} \to \mathcal{E}$ を関手とし、$\alpha \colon A \Rightarrow S F$ とします。 $\beta$ と $\beta F \circ A \eta = \alpha$ の変換は $\beta_Y = S(\varepsilon_Y) \circ \alpha_{G(Y)}$ です。 @thm:adj-unit-counit の 2 つの三角形の恒等式は、それが @eq:kan-left を満たし、それが唯一のものであることを示し、@exr:kan-prove-adjoints はこれを書き出します。 $A = 1_{\mathcal{C}}$ の場合、これは @eq:kan-adjoints の前半です。後半は付加文 $G^{\mathrm{op}} \dashv F^{\mathrm{op}}$ の二重ステートメントです。
:::

::: lean thm:kan-adjoints
:::

定理のように、すべての関手 $A$ が保持する Kan 拡張は絶対と呼ばれます。 @eq:kan-adjoints の後半では逆が成り立ちます。関手 $G \colon \mathcal{D} \to \mathcal{C}$ は、$\operatorname{Ran}_G 1_{\mathcal{D}}$ が存在し、$G$ がそれを保存するときに、正確に左随伴を持ち、その場合、左随伴は $\operatorname{Ran}_G 1_{\mathcal{D}}$ [@maclane1998, Section X.7] になります。

カテゴリとしてのポセットでは、コリミットは最小上限です。したがって、@eq:kan-pointwise と @eq:kan-adjoints は、ガロア結合 (@def:adj-galois) の上随伴の式 $G(y) = \max \{ x : F(x) \le y \}$ を与えます。 @fig:kan-adjoints は 1 つの $F$ に対して計算します。

::: figure fig:kan-adjoints {fig=f6-kan-adjoints width=0.95}
ガロア接続 $F(x) = \lceil x/3 \rceil$ の左 Kan 拡張としての右随伴。左: チェーン $P = \{0, 1, 2, 3, 4, 5, 6\}$ と $Q = \{0, 1, 2\}$。$F \colon P \to Q$ がインクで、その右側に隣接する $G(y) = 3 y$ がアクセントになっています。右: カンマ カテゴリ $(F \downarrow 1) = \{x : F(x) \le 1\} = \{0, 1, 2, 3\}$。その最大の要素は $3$ であるため、$P$ の限界は $3 = G(1)$ です。 $84$ のモノトーン マップ $L \colon Q \to P$ の中で、$G$ は、すべての $x$ に対して $x \le L(F(x))$ が最も少ないものであり、これは $\operatorname{Lan}_F(1_P)$ の普遍的な特性です。 $36$のモノトーンマップ$R \colon P \to Q$の中で、$F$は$y$全てに$R(G(y)) \le y$が入っているので$F = \operatorname{Ran}_G(1_Q)$が一番大きいです。
:::

さらに 2 つの付属語により、さらに 2 つのインスタンスが生成されます。

1. *自由モノイド。* $F \colon \mathsf{Set} \to \mathsf{Mon}$ がセットをその単語の自由モノイドに送信し、$U$ を忘却関手とします。次に、$U \cong \operatorname{Lan}_F 1_{\mathsf{Set}}$、ユニット $X \to U F(X)$ が長さ $1$ のワードに文字を送信します。
2. *指数関数。* @prop:adj-exponential、$- \times Y \dashv (-)^Y$ による $\mathsf{Set}$。つまり、$(-)^Y \cong \operatorname{Lan}_{- \times Y} 1_{\mathsf{Set}}$と$- \times Y \cong \operatorname{Ran}_{(-)^Y} 1_{\mathsf{Set}}$です。

## 左随伴は左 Kan 拡張を保持します

::: proposition prop:kan-preserve (左随伴は左 Kan 拡張を保持します)
$(L, \eta)$ を $K \colon \mathcal{C} \to \mathcal{D}$ に沿った $F \colon \mathcal{C} \to \mathcal{E}$ の左 Kan 拡張とし、$A \colon \mathcal{E} \to \mathcal{E}'$ を左随伴とします。次に、$(A L, A \eta)$ は、$K$ に沿った $A F$ の左 Kan 拡張です。二重に、右随伴は右 Kan 拡張を保持します。
:::

::: proof
$B$ を $A$ の右随伴とし、単位 $\nu$ と単位 $\mu$ を指定します。関手 $S \colon \mathcal{D} \to \mathcal{E}'$ の場合、3 つの全単射を構成します: $A L \Rightarrow S$ から $L \Rightarrow B S$ への $\beta \mapsto B \beta \circ \nu L$、次に $(L, \eta)$ から $F \Rightarrow B S K$ への @eq:kan-left、次に $\gamma \mapsto \mu S K \circ A \gamma$ から $A F \Rightarrow S K$。コンポジットは $\beta$ を送信します
$$ \mu S K \circ A B \beta K \circ A \nu L K \circ A \eta = \beta K \circ \mu A L K \circ A \nu L K \circ A \eta = \beta K \circ A \eta , $$
$\mu$ の自然性と三角形の恒等性 $\mu A \circ A \nu = 1$ によって。したがって、$\beta \mapsto \beta K \circ A \eta$ は全単射で、$(A L, A \eta)$ の @eq:kan-left になります。
:::

::: lean prop:kan-preserve
:::

3 つの例が続きます。

1. *コリミット。* @prop:kan-limits では、命題は、@thm:adj-preserves-limits と同様に、左随伴がコリミットを保存することを示しています。
2. *$\mathsf{Set}$ の積。* 関手 $- \times Y$ は左共結合です。したがって、$(\operatorname{Lan}_K F) \times Y$ は、$F \colon \mathcal{C} \to \mathsf{Set}$ ごとに、$K$ に沿った $F \times Y$ の左 Kan 拡張です。
3. *自由アーベル群。* 関手 $\mathbb{Z}[-] \colon \mathsf{Set} \to \mathsf{Ab}$ は、忘却関手に対して随伴されたままになります。したがって、$H$ セット $X$ の場合、置換モジュール $\mathbb{Z}[G \times_H X]$ は、$\mathsf{B}H \to \mathsf{B}G$ に沿った $\mathbb{Z}[X]$ の左 Kan 拡張であり、これが誘導表現です。

## すべての概念は Kan 拡張です

マクレーンは著書の一節を「すべての概念はKanの拡張である」[@maclane1998, Section X.7]と名付けました。この本では 5 つの事例に遭遇しました。

1. コリミットと制限は、$\mathcal{C} \to \mathsf{1}$ (@prop:kan-limits) に沿った Kan 拡張です。
2. 随伴関手は恒等関手の Kan 拡張です (@thm:kan-adjoints)。
3. 表現関手と米田補題。局所的に小さい $\mathcal{C}$ のオブジェクト $c$ は関手 $c \colon \mathsf{1} \to \mathcal{C}$ であり、$(c \downarrow d)$ は $\mathcal{C}(c, d)$ 上の離散圏です。したがって、@eq:kan-pointwise は $\operatorname{Lan}_c \{\ast\} = \operatorname{Hom}(c, -)$ を与え、@eq:kan-left は、変換 $\operatorname{Hom}(c, -) \Rightarrow S$ が共変米田補題 (@cor:yon-covariant) である $S(c)$ の要素に対応することを示します。
4. 誘導および共誘導 $G$ セットは、$\mathsf{B}H \to \mathsf{B}G$ (@sec:kan-induced) に沿った Kan 拡張です。
5. @sec:kan-density の密度定理は、プレシーブの恒等関手は、それ自体に沿ったヨネダ埋め込みの Kan 拡張であると述べています。

::: check chk:kan-adjoints
1. @fig:kan-adjoints のガロア結合の場合、点別公式で $(\operatorname{Ran}_G 1_Q)(4)$ を計算し、$F(4)$ と比較します。
2. 対角関数 $\Delta \colon \mathsf{Set} \to \mathsf{Set} \times \mathsf{Set}$ は積関数に左隣接されます。積関手を $\Delta$ に沿った $1_{\mathsf{Set}}$ の左 Kan 拡張として書き、その単位を与えます。
3. $\mathcal{C}$ をポセット $0 < 1$ とし、$c = 1$ とします。両方のオブジェクトで $\operatorname{Lan}_c \{\ast\}$ を計算します。
:::
