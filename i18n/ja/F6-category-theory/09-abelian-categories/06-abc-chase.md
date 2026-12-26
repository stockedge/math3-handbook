---
title: ダイアグラムの追跡
---

このセクションでは、モジュールの 5 つの補題、スネークの補題、および 3 × 3 の補題を証明します。証明は可換図の周囲の要素を追跡し、この方法は図追跡と呼ばれます。 @sec:abc-embedding は、同じ補題がすべてのアーベル圏で成り立つことを示しています。

## 要素を追う

**ダイアグラムチェイス**は、次の要素によって正確な行を持つモジュールの可換ダイアグラムに関するステートメントを証明します。各ステップでは、マップを適用して通勤用の正方形を使用する、正確性を使用してプリイメージを見つける、またはマップがモノラルまたはエピであることを使用するという 3 つの動作のいずれかを使用します。 5 つの補題が最初の例です。

::: theorem thm:abc-five (5つの補題)
$R$ をリングとし、$R$ モジュールの可換図を考えます。
$$ \begin{array}{ccccccccc} A_1 & \xrightarrow{f_1} & A_2 & \xrightarrow{f_2} & A_3 & \xrightarrow{f_3} & A_4 & \xrightarrow{f_4} & A_5 \\ \downarrow a_1 & & \downarrow a_2 & & \downarrow a_3 & & \downarrow a_4 & & \downarrow a_5 \\ B_1 & \xrightarrow{g_1} & B_2 & \xrightarrow{g_2} & B_3 & \xrightarrow{g_3} & B_4 & \xrightarrow{g_4} & B_5 \end{array} $$
正確な行で。

1. $a_2$ と $a_4$ がモノラルで、$a_1$ がエピの場合、$a_3$ はモノラルになります。
2. $a_2$ と $a_4$ がエピで、$a_5$ がモノラルの場合、$a_3$ はエピになります。
3. $a_1$ がエピ、$a_2$ と $a_4$ が同型、$a_5$ がモノの場合、$a_3$ は同型です。
:::

::: proof
パート 1 では、$x \in A_3$ を $a_3(x) = 0$ にします。次に、$a_4(f_3(x)) = g_3(a_3(x)) = 0$、つまり、$a_4$ がモノラルであるため、$f_3(x) = 0$ になります。正確には、$A_3$、一部の $y \in A_2$ では $x = f_2(y)$ です。次に、$g_2(a_2(y)) = a_3(f_2(y)) = 0$、つまり、正確には $B_2$、一部の $z' \in B_1$ については $a_2(y) = g_1(z')$ になります。 $a_1$はエピなので、一部の$z \in A_1$は$z' = a_1(z)$。次に、$a_2(f_1(z)) = g_1(a_1(z)) = a_2(y)$、$a_2$はモノラルなので、$f_1(z) = y$になります。つまり、$x = f_2(f_1(z)) = 0$、$a_3$はモノラルです。

パート 2 はデュアル チェイスで、@exr:abc-prove-five が実行します。モジュールの全単射準同型は同型であるため、パート 3 はパート 1 と 2 から続きます。
:::

::: lean thm:abc-five
:::

@fig:abc-five はパート 1 でチェイスの 6 つのステップを示します。

::: figure fig:abc-five {fig=f6-abc-five width=0.95}
5 つの補題と、中央の写像が単写であることを証明する図の追跡。左: 5 つのオブジェクトの正確な 2 行と 4 つの通勤正方形。 $a_1$ が準同型、$a_2$ と $a_4$ が同型、$a_5$ が単型の場合、$a_3$ は同型となります。右: $A_3$ の $x$ から $a_3(x) = 0$ を使用した $a_3$ モノラルの追跡。ステップ 1 は $a_3(x) = 0$ です。ステップ 2: $a_4(f_3(x)) = g_3(a_3(x)) = 0$、つまり $f_3(x) = 0$ は $a_4$ としてモノラルです。ステップ 3: $A_3$ での正確さによる $x = f_2(y)$。ステップ 4: $g_2(a_2(y)) = a_3(x) = 0$、したがって、正確には $B_2$ で $a_2(y) = g_1(z')$ になります。ステップ5: $a_1$としての$z' = a_1(z)$はエピです。ステップ 6: $a_2(f_1(z)) = g_1(z') = a_2(y)$、したがって $y = f_1(z)$ ($a_2$ はモノラル)、および $x = f_2(f_1(z)) = 0$。プログラムは、各オブジェクトが $\mathbb{Z}/12$ であり、各マップが $\mathbb{Z}/12$ の要素で乗算されている場合に、仮説を満たすすべての $73728$ 図の補題をチェックします。
:::

3 つの例が続きます。

1. *短い 5 つの補題。* $A_1 = A_5 = B_1 = B_5 = 0$ を考えてみましょう。外側のマップが同型である短い正確なシーケンス $0 \to A \to B \to C \to 0$ のマップの場合、中央のマップは同型です。
2. *分割。* $0 \to A \xrightarrow{f} B \xrightarrow{g} C \to 0$ を短く正確にし、$r \colon B \to A$ が $r f = 1_A$ を満たすようにします。次に、$(r, g) \colon B \to A \oplus C$ は、$A$ および $C$ のアイデンティティを持つ分割シーケンスへのマップになります。短い 5 つの補題によって、これは同型写像であり、分割補題 (@thm:modh-split) の一部です。
3. *有限グループ* パッケージのテスト `TestFive` は、$\mathbb{Z}/12$ 上の 4 つの乗算の正確な行 $72$ を見つけます。このような 2 つの行から、$\mathbb{Z}/12$ の単位を外側の垂直マップとランダムな中央マップとして、$40000$ ダイアグラムを描画します。交換する $182$ ダイアグラムはパート 3 の仮説を満たしており、それぞれのダイアグラムの $a_3$ はユニット $1, 5, 7, 11$ の 1 つです。

補題は、一部のマップが存在しないことも示しています。シーケンス $0 \to \mathbb{Z}/2 \to \mathbb{Z}/4 \to \mathbb{Z}/2 \to 0$ と $0 \to \mathbb{Z}/2 \to \mathbb{Z}/2 \oplus \mathbb{Z}/2 \to \mathbb{Z}/2 \to 0$ は同じ外部項を持ちます。両端に恒等性を持つそれらの間の交換マップは、短い 5 つの補題による同型写像になります。中間グループは同型ではないため、そのようなマップは存在しません。

## ヘビの補題

2 つの短い正確なシーケンスのマップにより、3 つの垂直マップのカーネル間およびコーカーネル間のマップが得られます。スネーク補題は、2 つの短いシーケンスを 6 つの項からなる 1 つの正確なシーケンスに結合します。接続マップ $\delta$ は最後のカーネルから最初のコーカーネルまで進み、図の図では蛇のように曲がりくねっています。

::: theorem thm:abc-snake (ヘビの補題)
$R$ をリングとし、$R$ モジュールの可換図を考えます。
$$ \begin{array}{cccccccc} & & A & \xrightarrow{i} & B & \xrightarrow{p} & C & \to 0 \\ & & \downarrow a & & \downarrow b & & \downarrow c \\ 0 \to & & A' & \xrightarrow{i'} & B' & \xrightarrow{p'} & C' \end{array} $$
正確な行で。次に、次のような準同型 $\delta \colon \ker c \to \operatorname{coker} a$ があります。
$$ \ker a \to \ker b \to \ker c \xrightarrow{\delta} \operatorname{coker} a \to \operatorname{coker} b \to \operatorname{coker} c $$
は正確です。他のマップは $i$、$p$、$i'$、および $p'$ から取得されます。 $i$ がモノラルの場合、$\ker a \to \ker b$ はモノラルになります。 $p'$ がエピの場合、$\operatorname{coker} b \to \operatorname{coker} c$ はエピです。
:::

::: proof
マップ $i$ は、$b(i(x)) = i'(a(x))$ から $\ker a$ を $\ker b$ に送信します。同様に、$p$ は $\ker b$ を $\ker c$ に送信します。マップ $i'$ は $\operatorname{im} a$ を $\operatorname{im} b$ に送信するため、$\operatorname{coker} a \to \operatorname{coker} b$ が誘発され、$p'$ は $\operatorname{coker} b \to \operatorname{coker} c$ を誘発します。

$\delta$ を定義するには、$z \in \ker c$ とします。 $p$はエピなので、一部の$y \in B$は$z = p(y)$。次に、$p'(b(y)) = c(p(y)) = c(z) = 0$、つまり $x \in A'$ の場合は $b(y) = i'(x)$、正確には $B'$ になります。 $i'$ はモノラルなので、この $x$ はユニークです。 $\delta(z) = x + \operatorname{im} a$を入れてください。 $y_1$ が $z$ の別のリフトである場合、$p(y - y_1) = 0$、つまり $w \in A$ の場合は $y - y_1 = i(w)$ になります。次に $b(y - y_1) = b(i(w)) = i'(a(w))$ となるため、$x$ の 2 つの値は $a(w) \in \operatorname{im} a$ だけ異なります。したがって、$\delta(z)$はリフトに依存しません。 $y$ が $z$ をリフトし、$y_1$ が $z_1$ をリフトする場合、$y + y_1$ は $z + z_1$ をリフトし、$r y$ は $r z$ をリフトするため、$\delta$ は準同型です。

$\ker c$ での正確さ: $y \in \ker b$ の場合、$p(y)$ を $y$ だけ持ち上げると、$b(y) = 0$ から $x = 0$ が得られるため、$\delta(p(y)) = 0$ になります。逆に、$\delta(z) = 0$ とすると、$w \in A$ の場合は $x = a(w)$ になります。次に、$b(y - i(w)) = i'(x) - i'(a(w)) = 0$、つまり $y - i(w) \in \ker b$、そして $p(y - i(w)) = p(y) = z$ となります。

$\operatorname{coker} a$ での正確さ: $\delta(z)$ のクラスは、$\operatorname{coker} b$ の $i'(x) = b(y)$ のクラス ($0$) にマップされます。逆に、一部の $y \in B$ については、$x \in A'$ と $i'(x) = b(y)$ を組み合わせます。次に、$c(p(y)) = p'(b(y)) = p'(i'(x)) = 0$、つまり $z = p(y) \in \ker c$、そして定義により $\delta(z) = x + \operatorname{im} a$ となります。 $\ker b$ と $\operatorname{coker} b$ での正確性、および最後の 2 つのステートメントは同じ種類の追跡であり、@exr:abc-prove-snake はそれらを実行します。
:::

::: lean thm:abc-snake
:::

@fig:abc-snake は、$\delta$ の構造と、$\delta$ が同型である例を示します。

::: figure fig:abc-snake {fig=f6-abc-snake width=0.95}
スネーク補題: 正確な行のマップは、垂直マップのカーネルとコーカーネルを通る 6 項の正確なシーケンスを与えます。左: 行 $A \to B \to C \to 0$ および $0 \to A' \to B' \to C'$ と垂直マップ $a$、$b$、$c$。接続マップ $\delta \colon \ker c \to \operatorname{coker} a$ は、$B$ で $z$ を $y$ に持ち上げ、$y$ を $b$ で $A'$ のイメージに送信し、$\operatorname{coker} a$ でプリイメージのクラスを取得します。右: 両方の行は $0 \to \mathbb{Z}/2 \to \mathbb{Z}/4 \to \mathbb{Z}/2 \to 0$ で、垂直マップは $0$、$2$、および $0$ です。 6 つのグループにはそれぞれ $2$ 要素があり、$\delta$ は同型写像です。プログラムは、正方形が交換され、行が正確であることをチェックし、$\delta$ がリフトに依存しないことをチェックし、シーケンスの内側の 4 つの場所での正確性をチェックします。
:::

3 つの例が続きます。

1. *乗算。* 両方の行を $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ とし、各垂直マップを奇数整数 $n$ で乗算します。 $\mathbb{Z}/2$ では、このマップは $1$ であり、$\operatorname{coker} a = \operatorname{coker} b = \mathbb{Z}/n$ を除く 6 つのグループすべてが消えます。シーケンスによると、$\mathbb{Z}/n \to \mathbb{Z}/n$ は同型であり、$2$ による乗算であり、可逆 mod $n$ です。
2. *整数 mod $6$.* `TestSnakeZ6` では、両方の行が $0 \to \mathbb{Z}/2 \to \mathbb{Z}/6 \to \mathbb{Z}/3 \to 0$ であり、各垂直マップは $k$ で乗算されます。 $k = 2$ の場合、6 つのグループの順序は $2, 2, 1, 2, 2, 1$ であり、$k = 3$ の場合、6 つのグループの順序は $1, 3, 3, 1, 3, 3$ です。
3. *注文。* $0$ で始まり、終わる有限グループの正確なシーケンスでは、注文の交互の積は $1$ になります。有限群の短い正確な行の場合、6 項シーケンスは $0$ で始まり、終わります。したがって、比率 $|\operatorname{coker} b| / |\ker b|$ は、$a$ と $c$ の同じ比率の積になります。

パッケージは、すべてのリフトを試行することにより、有限グループの $\delta$ を計算します。

::: algorithm alg:abc-snake (有限群上の接続マップ)
1. $z \in \ker c$ にして、$d$ を none に設定します
2. 各 $y \in B$ と $p(y) = z$
3. | $i'(x) = b(y)$ で $x \in A'$ を見つけます。何もない場合は失敗します
4. | $e$ を $A' / \operatorname{im} a$ の $x$ のクラスにする
5. | $d$ が none ではなく、$d \ne e$ の場合は失敗します。それ以外の場合は、$d = e$ を設定します
6. $d$を返す
:::

::: lean alg:abc-snake
:::

ステップ 3 では $A'$ を検索するため、コストは $O(|B| \, |A'|)$ の評価にステップ 4 の各クラスの $O(|\operatorname{im} a|)$ の加算を加えたものになります。失敗しない実行では、$\delta(z)$ がリフトに依存していないことを確認します。ここにループの本体があります。

```go file=examples/F6/abelian/abelian.go region=snake
y := s.B.Src.Element(i)
if s.C.Src.Index(s.P.Apply(y)) != s.C.Src.Index(z) {
    continue // y is not a lift of z
}
by := s.B.Apply(y) // P2(b(y)) = c(P(y)) = c(z) = 0
x := -1            // the unique x in A2 with I2(x) = b(y)
for j := 0; j < s.I2.Src.Order(); j++ {
    if s.I2.Dst.Index(s.I2.Apply(s.I2.Src.Element(j))) == s.B.Dst.Index(by) {
        x = j
    }
}
if x < 0 {
    return 0, fmt.Errorf("abelian: b(y) is not in the image of I2")
}
cls := coset(s.A.Dst, imA, s.A.Dst.Element(x)) // δ(z) = x + im a
```

## 3×3の補題

::: lemma lem:abc-three-by-three (The three by three lemma) {lean="none: the proof is three diagram chases on modules with nine objects and twelve maps, or the snake lemma moved over from modules, over 150 lines in all"}
3 つの行 $0 \to A_1 \to A_2 \to A_3 \to 0$、$0 \to B_1 \to B_2 \to B_3 \to 0$、および $0 \to C_1 \to C_2 \to C_3 \to 0$ と、$j = 1, 2, 3$ の正確な列 $0 \to A_j \to B_j \to C_j \to 0$ を持つ $R$ モジュールの可換図を考えてみましょう。最初の 2 行が正確であれば、3 行目も正確です。
:::

::: proof
縦方向のマップ $\alpha_j \colon A_j \to B_j$ を使用して、マップの 1 行目から 2 行目まで @thm:abc-snake を適用します。各 $\alpha_j$ はモノラルであるため、そのカーネルは $0$ で、そのコーカーネルは $B_j \to C_j$ です。図は可換であり、$B_j \to C_j$ はエピであるため、コーカーネル間のマップは 3 行目のマップ $C_1 \to C_2 \to C_3$ です。 6 項の数列は $0 \to 0 \to 0 \to C_1 \to C_2 \to C_3$ で、$C_2$ で正確です。 $C_1$ での正確さは、$C_1 \to C_2$ のカーネルが $\ker \alpha_3 = 0$ のイメージであるため、モノラルであることを示しています。マップ $B_2 \to B_3$ はエピなので、$C_2 \to C_3$ はエピです。したがって、$0 \to C_1 \to C_2 \to C_3 \to 0$ が正確です。
:::

たとえば、最初の 2 行を両方とも $0 \to \mathbb{Z} \xrightarrow{i_1} \mathbb{Z}^2 \xrightarrow{p_2} \mathbb{Z} \to 0$ とし、各マップ $\alpha_j$ を $2$ で乗算するとします。列は $n = 1, 2, 1$ の $0 \to \mathbb{Z}^{n} \xrightarrow{2} \mathbb{Z}^{n} \to (\mathbb{Z}/2)^{n} \to 0$ であり、補題は $0 \to \mathbb{Z}/2 \to (\mathbb{Z}/2)^2 \to \mathbb{Z}/2 \to 0$ が正確であることを示しています。

::: check chk:abc-chase
1. 5 つの補題のうち、パート 1 で使用されない仮説はどれですか?
2. 両方の行 $0 \to \mathbb{Z} \xrightarrow{2} \mathbb{Z} \to \mathbb{Z}/2 \to 0$ と垂直マップ $0$、$0$、$0$ を含むスネーク ダイアグラムの $\delta$ を計算します。
3. 行 $0 \to \mathbb{Z} \xrightarrow{1} \mathbb{Z} \to 0 \to 0$ と垂直マップ $3$、$3$、$0$ に対して、6 項シーケンスを書き込みます。
:::
