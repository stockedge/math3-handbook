---
title: Δシステムと失われた基数の計算
---

この章の 2 つの部分をプログラムに割り当てることができます。 Δ系補題の証明は、有限族にも適用できる方法です。そして、@prop:pcar-collapse は、崩壊によって $M$ のどの基数が削除され、他の基数がどの新しい名前を取得するかを示すルールです。プログラムは`examples/F9/chains`にあります。

## ファインダー

@thm:pcar-delta-system の証明の最後のステップでは、バインドされた $\gamma$、$\gamma$ の下のルート $R$、そして $\gamma$ 以降の部分に共通点がない設定という 3 つの選択肢を使用します。有限家族では、$\gamma$ を与えるフォーダーの補題はありません。それらすべてを試してみます。

::: algorithm alg:pcar-delta (Δシステムを見つける)
入力: 自然数の有限集合の有限族 $(A_i)_{i < n}$。出力: $(A_i)_{i \in J}$ がルート $R$ を持つΔシステムとなるようなインデックスのセット $J$ とセット $R$。

1. $A_i$ の最大の要素でインデックスを並べ替えます。
2. $0$ からファミリーの最大数より 1 つ多い数までの各 $\gamma$ について:
1. $A_i \cap \gamma$ がグループ内のセット $R$ と同じになるように、セット $A_i$ をグループに入れます。
2. 各グループでセットを順番に検討し、$A_i \setminus \gamma$ がすでに取得したセット $A_j \setminus \gamma$ と共通点がない場合は、$A_i$ を取得します。
3. 見つかった最大のコレクションとその $R$ を公開します。
:::

出力はΔ方式です。 $A_i$ と $A_j$ を両方とも 1 つのグループにすると、$\gamma$ 以降、$A_i \cap A_j \cap \gamma = R$、$A_i$、$A_j$ には共通点がありません。つまり$A_i \cap A_j = R$。プログラムでは、`lower` と `upper` がセットの 2 つの部分です。

```go file=examples/F9/chains/delta.go region=find
for gamma := 0; gamma <= top+1; gamma++ {
    groups := map[string]*System{} // one system for each root below gamma
    used := map[string]map[int]bool{}
    for _, i := range order { // by the largest element
        lower, upper := split(family[i], gamma)
        key := fmt.Sprint(lower)
        if groups[key] == nil {
            groups[key], used[key] = &System{Root: lower}, map[int]bool{}
        }
        if meets(upper, used[key]) {
            continue
        }
        for _, x := range upper {
            used[key][x] = true
        }
        groups[key].Members = append(groups[key].Members, i)
    }
    best = larger(best, groups)
}
```

::: example ex:pcar-finder (8セット)
$\{0, 2, 5\}$、$\{1, 3, 5\}$、$\{0, 2, 6\}$、$\{0, 4, 7\}$、$\{0, 2, 8\}$、$\{1, 2, 9\}$、$\{0, 2, 6, 11\}$、$\{0, 2, 10\}$ のセットを考えてみましょう。 $\gamma = 3$ の場合、$R = \{0, 2\}$ のグループには、上部パーツ $\{5\}$、$\{6\}$、$\{8\}$、$\{10\}$、$\{6, 11\}$ の 5 つのセットがあります。最初の 4 つは取得されますが、$\{6, 11\}$ には $6$ が含まれているため、取得されません。他の $\gamma$ はこれ以上のものはありません。結果は、ルート $\{0, 2\}$ を持つ $\{0, 2, 5\}$、$\{0, 2, 6\}$、$\{0, 2, 8\}$、$\{0, 2, 10\}$ になります。
:::

ファインダーは常に最大のΔシステムを提供するとは限りません。セットの最初の要素であるルートのみが検索されます。無限の証明では、フォーダーの補題がこの種の大規模なシステムを見つけるため、同じ制限は害を及ぼしません。少人数のご家族の場合は、完全な検索が可能です。次の表は、乱数発生器が作成した $\{0, \dots, 19\}$ のさまざまな 3 要素サブセットのリスト内の最初の $n$ セットの 2 つを比較しています。

| $n$ |メンバーが見つかりました |最大のΔ系のメンバー |
| --- | --- | --- |
| 10 | 4 | 4 |
| 20 | 4 | 6 |
| 40 | 5 | 6 |
| 80 | 6 | 9 |

数値はゆっくりと増加します。これは補題の有限側です。特定のサイズの Δ システムが発生する前に、家族には多くのメンバーが必要です。無限 $\theta$ の場合、ファミリと Δ システムは同じサイズを持つことができます。

## 枢機卿のテーブル

$M$ で GCH を true とします。プログラムは基数 $\aleph_{\omega \cdot a + b}$ を自然数のペア $(a, b)$ として保存します。崩壊 $\operatorname{Fn}(\aleph_k, \lambda, \aleph_k)$ の場合、@eq:pcar-gch-collapse によって $\rho = \lambda^{<\aleph_k}$ を計算します。この範囲では、特異な基数は $\aleph_{\omega \cdot a}$ と $a \ge 1$ であり、それらは共同ファイナリティ $\omega$ を持ちます。

```go file=examples/F9/chains/cardinals.go region=collapse
singular := lambda.Limit > 0 && lambda.Finite == 0
if singular && k > 0 { // cf(lambda) = omega < aleph_k
    return Gap{k, lambda.Next()}
}
return Gap{k, lambda}
```

$\aleph_k$ より上の基数から $\rho$ までの基数が削除されます。ギャップ後の最初の基数は $\aleph_{k + 1}$ になり、次の基数は $\aleph_{k + 2}$ になります。 $\rho = \aleph_b$ が有限の $b$ である場合、$\aleph_\omega$ 以降の名前は変更されません。$1 + \omega = \omega$ のように、制限はシフトを吸収します。

| $M$の枢機卿 | $\aleph_0$ | | | | $\aleph_4$ | $\aleph_\omega$ | $\aleph_{\omega + 1}$ | $\aleph_{\omega + 2}$ |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| $\operatorname{Fn}(\omega, \omega_1)$ | $\aleph_0$ |失われた | | | | $\aleph_\omega$ | $\aleph_{\omega + 1}$ | $\aleph_{\omega + 2}$ |
| $\operatorname{Fn}(\omega_1, \omega_3, \omega_1)$ | $\aleph_0$ | |失われた |失われた | | | $\aleph_{\omega + 1}$ | $\aleph_{\omega + 2}$ |
| $\operatorname{Fn}(\omega, \omega_\omega)$ | $\aleph_0$ |失われた |失われた |失われた |失われた |失われた | | |
| $\operatorname{Fn}(\omega_1, \omega_\omega, \omega_1)$ | $\aleph_0$ | |失われた |失われた |失われた |失われた |失われた | |

各箱には$M[G]$の枢機卿の名前が書かれているか、紛失したと書かれています。最初の行は @ex:pcar-collapse-omega-one で、他の行は @ex:pcar-collapse-table です。 @ex:pcar-lost のモデル上の $\operatorname{Fn}(\omega_3 \times \omega_1, 2, \omega_1)$ の場合、プログラムは $\aleph_1$ から $2^{\aleph_0} = \aleph_2$ までのギャップを入力として取得します。 $\aleph_2$ を削除し、$\aleph_3$ の名前を $\aleph_2$ に変更します。

::: check chk:pcar-computing
1. $\{0, 1\}$、$\{0, 2\}$、$\{1, 2\}$、$\{0, 3\}$ で @alg:pcar-delta を手動で実行します。どの $\gamma$ が最大のシステムを提供しますか?
2. 発見者がファミリー $\{0, 9\}$、$\{1, 9\}$、$\{2, 9\}$ 内で見逃している 3 つのメンバーを含む Δ システムを与えるか、1 つを見つけることを示します。
3. $\operatorname{Fn}(\omega_2, \omega_{\omega + 1}, \omega_2)$ の行をテーブルに追加します。
:::
