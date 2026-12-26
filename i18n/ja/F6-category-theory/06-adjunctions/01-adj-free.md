---
title: 自由で忘れっぽい
---

フリー オブジェクトは、一連のジェネレーターが提供できる最も一般的なオブジェクトです。このセクションでは、自由群の普遍的性質をホム集合間の全単射として記述し、その全単射が自然であることを確認します。自由アーベル群、自由加群、多項式環は同じパターンに従います。

## フリーグループ

$S$をセットとします。フリーグループ $F(S)$ は、$s \in S$ の文字 $s$ および $s^{-1}$ 内の縮小された単語のグループです (A3、第 11 章)。各文字は長さ 1 の単語なので、マップがあります
$$ \eta_S \colon S \to U(F(S)), \qquad s \mapsto s , $$
ここで、$U \colon \mathsf{Grp} \to \mathsf{Set}$ は忘却関手です。 @ex:fnt-free により、$F$ は関手 $\mathsf{Set} \to \mathsf{Grp}$ になります。写像 $u \colon S' \to S$ は、各文字 $s'$ を $u(s')$ に置き換えて縮小する準同型 $F(u)$ を与えます。

A3 は自由群 (@thm:pres-universal) の普遍的性質を証明しました。群 $G$ と写像 $f \colon S \to G$ の場合、すべての $s \in S$ に対して $\bar f(s) = f(s)$ との準同型 $\bar f \colon F(S) \to G$ が 1 つだけ存在します。これを 2 つのホームセットに関するステートメントとして解釈します。セット $\mathsf{Grp}(F(S), G)$ は準同型 $F(S) \to G$ を保持し、セット $\mathsf{Set}(S, U(G))$ は $S$ から $G$ の基になるセットまでのすべてのマップを保持します。

::: proposition prop:adj-free-group (ホームセットの全単射としての自由グループ)
各セット $S$ および各グループ $G$ のマップ
$$ \varphi_{S, G} \colon \mathsf{Grp}(F(S), G) \to \mathsf{Set}(S, U(G)), \qquad h \mapsto U(h) \circ \eta_S , $$
は全単射です。 $S$ と $G$ では自然です: マップ $u \colon S' \to S$ と準同型射 $k \colon G \to G'$ の場合、
$$ \varphi_{S', G'}(k \circ h \circ F(u)) = U(k) \circ \varphi_{S, G}(h) \circ u . $$
:::

::: proof
マップ $U(h) \circ \eta_S$ は $s$ を $h(s)$ に送信するため、文字に対する $h$ の制限になります。 @thm:pres-universal により、各マップ $f \colon S \to U(G)$ は、ちょうど 1 つの準同型写像 $\bar f$ の制限になります。したがって、$f = \varphi_{S, G}(\bar f)$ であるため、$\varphi_{S, G}$ はオンであり、同じ制限を持つ 2 つの準同型写像は等しいため、1 対 1 です。

自然さを求めるなら、$s' \in S'$ とします。準同型 $F(u)$ は、文字 $s'$ を文字 $u(s')$ に送信します。それで
$$ (k \circ h \circ F(u))(s') = k(h(u(s'))) = \big(U(k) \circ \varphi_{S, G}(h) \circ u\big)(s') , $$
そして 2 つのマップ $S' \to U(G')$ は一致します。
:::

::: lean prop:adj-free-group
:::

@fig:adj-free は、$S = \{a, b\}$ および $G = S_3$ の全単射を示します。 $\varphi(a) = (1\,2)$ および $\varphi(b) = (1\,2\,3)$ と、$\bar\varphi$ をこれらの値が定義する準同型とします。 A3 と同様に、右から左へ順列を構成します。つまり、$\bar\varphi(ab) = (1\,2)(1\,2\,3) = (2\,3)$、$1 \mapsto 2 \mapsto 1$、$2 \mapsto 3 \mapsto 3$、$3 \mapsto 1 \mapsto 2$以降です。 $\bar\varphi(ba) = (1\,3)$と$\bar\varphi(b^2) = (1\,3\,2)$も同様です。 $S_3$ のすべての要素は値であるため、$\bar\varphi$ がオンになります。

全単射は準同型をカウントします。写像 $\{a, b\} \to S_3$ は $S_3$ の要素のペアであるため、$6^2 = 36$ の準同型 $F(\{a, b\}) \to S_3$ が存在します。一般に、$n$ の自由群からの準同型写像は、有限群 $G$ 番号 $|G|^n$ に変換されます。

## なぜ自然さが重要なのか

2 つの hom 集合間の全単射は、それ自体ではほとんど意味を持ちません。同じサイズの 2 つの集合の間には常に全単射があります。全単射 $\varphi$ は選択肢に依存しないので便利です。 @prop:adj-free-group の方程式は、$\varphi$ を実行する前または後にジェネレーターのセットまたはターゲット グループを変更しても、同じ結果が得られる可能性があることを示しています。

ここでは、$G$ での自然性の使用法を示します。 ＺＸＱ１ＱＸＺを準同型写像とし、ＺＸＱ２ＱＸＺを準同型写像とする。したがって、$k \circ h$ は、文字上の値が $k(h(s))$ である準同型写像です。 $S$ の自然さは、ジェネレーターについても同じことを示しています。サブセットの包含 $u \colon S' \to S$ の場合、$h \circ F(u)$ は、$S'$ によって生成されたサブグループに対する $h$ の制限であり、その文字上の値は $h$ の値です。

自然性も全単射を特定します。米田補題 (@cor:yon-covariant) により、自然全単射 $\mathsf{Grp}(F(S), -) \cong \mathsf{Set}(S, U(-))$ は $1_{F(S)}$ の画像によって決定されます。この画像は $\eta_S$、各文字を自分自身に送信するマップです。 @sec:adj-definitionはこれを付属の単位とします。

## さらに 3 つの無料オブジェクト

オブジェクトに何らかの根拠がある場合は常に、同じ証明が機能します。いずれの場合も、忘却関手 $U$ には、反対方向に向かう自由関手 $F$ があります。集合 $S$ から $U(Y)$ へのマップは、$F(S)$ から $Y$ への射へ正確に一方向に拡張されます。

::: example ex:adj-free-three (自由アーベル群、自由モジュール、多項式環)
1. *自由アーベル群。* 集合 $S$ の場合、$\mathbb{Z}^{(S)}$ を、基底 $e_s$ (@ex:fnt-free) を持つ、有限集合の外側でゼロである関数 $S \to \mathbb{Z}$ の群とする。有限 $S$ の場合、それは $|S|$ 要素 (A3、@def:fab-free-abelian) を基底とする [[free-abelian-group|free abelian group]] です。アーベル群 $A$ の場合、準同型 $h \colon \mathbb{Z}^{(S)} \to A$ は値 $h(e_s)$ によって決定され、値のあらゆる選択が発生します。したがって、$h \mapsto (s \mapsto h(e_s))$ は全単射 $\mathsf{Ab}(\mathbb{Z}^{(S)}, A) \cong \mathsf{Set}(S, U(A))$ です。
2. *無料モジュール。* $R$ をリングにします。モジュール $R^{(S)}$ は、基本 $(e_s)_{s \in S}$ を持つ [[無料モジュール|無料モジュール]] です。 A4、@thm:modh-free-universalにより、$R$線形マップ$R^{(S)} \to N$は、$N$の要素のファミリー$(n_s)$と同じです。つまり$\mathsf{Mod}_R(R^{(S)}, N) \cong \mathsf{Set}(S, U(N))$。パート 1 は $R = \mathbb{Z}$ のケースです。
3. *多項式リング。* $A$ を可換リングとします。 A4、@prop:pring-universal と $R = \mathbb{Z}$ により、リング準同型 $\mathbb{Z}[x] \to A$ は $x$ の画像によって決定され、準同型 $\mathbb{Z} \to A$ は一意であるため、すべての画像が発生します。つまり$\mathsf{CRing}(\mathbb{Z}[x], A) \cong \mathsf{Set}(\{x\}, U(A))$。 $n$ での帰納法により、$n$ 変数の [[多項式リング|多項式リング]] にも同じことが当てはまります: $\mathsf{CRing}(\mathbb{Z}[x_1, \dots, x_n], A) \cong \mathsf{Set}(\{x_1, \dots, x_n\}, U(A))$。任意のセット $S$ について、$\mathbb{Z}[S]$ を $s \in S$ の変数 $x_s$ の多項式の環とします。各多項式には有限の多くの変数が含まれるため、有限の場合は $\mathsf{CRing}(\mathbb{Z}[S], A) \cong \mathsf{Set}(S, U(A))$ になります。

いずれの場合も、全単射はジェネレータに対する制限であり、@prop:adj-free-group のように自然性がチェックされます。
:::

もう 1 つのケースは自由モノイドです。集合 $S$ の場合、$S^\ast$ を $S$ の文字の有限単語 $s_1 s_2 \cdots s_n$ の集合とし、空の単語を単位とし、連結を積とします。モノイド準同型 $h \colon S^\ast \to M$ は $s_1 \cdots s_n$ を $h(s_1) \cdots h(s_n)$ に送らなければならず、$h(s)$ の任意の値はこの式によって準同型を与えます。つまり$\mathsf{Mon}(S^\ast, M) \cong \mathsf{Set}(S, U(M))$。ここでは、取り消す逆行列がないため、リダクションは必要ありません。

## 自由形式のないオブジェクト

すべての忘れっぽい関手に自由関手があるわけではありません。集合 $S$ によって生成されるフィールドは、マップ $S \to K(S)$ を持つフィールド $K(S)$ となり、フィールド $L$ へのすべてのマップ $S \to L$ はちょうど 1 つのフィールド準同型 $K(S) \to L$ に拡張されます。 $S = \varnothing$ を取得してください。この場合、$K(\varnothing)$ は各体に対してちょうど 1 つの準同型を持ちます。体準同型は 1 対 1 であり、特性を固定します。したがって、$K(\varnothing)$ は、$2$ および $0$ の特性を持つ $\mathbb{F}_2$ と $\mathbb{Q}$ の両方にマップされます。これは不可能であるため、フィールドからセットへの忘却関手には自由関手はありません。 @sec:adj-preserves は、この種の一般的なテストを提供します。

::: check chk:adj-free
1. $3$ 文字から $\mathbb{Z}/2$ までの自由グループからの準同型はいくつありますか?フリーアーベルグループ$\mathbb{Z}^3$から$\mathbb{Z}/2$へ？
2. $\varphi(a) = (1\,2)$ と $\varphi(b) = (1\,2\,3)$ を @fig:adj-free のようにします。 $\bar\varphi(a b a^{-1})$を計算します。
3. $u \colon \{c\} \to \{a, b\}$ が $c$ を $b$ に送信します。準同型 $F(u) \colon F(\{c\}) \to F(\{a, b\})$ を記述し、@prop:adj-free-group を使用して @fig:adj-free の $\bar\varphi$ に対する $\varphi(\bar\varphi \circ F(u))$ を計算します。
:::
